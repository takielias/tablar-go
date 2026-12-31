package main

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// User is a member or an admin.
type User struct {
	model.Model

	ID            int64
	Name          string
	Email         string
	Admin         bool
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Role describes what the user may do.
func (u User) Role() string {
	if u.Admin {
		return "admin"
	}

	return "member"
}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func listUsers(r *web.Request) *web.Response {
	users, err := model.Query[User]().OrderBy("name").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.View("users", map[string]any{"Users": users})
}

func editUser(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manageApp); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("edit", map[string]any{"User": user, "Self": user.ID == r.User[User]().ID})
}

type userForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
	Admin bool   `json:"admin"`
}

func (userForm) Authorize(r *web.Request) error { return auth.Authorize(r, manageApp) }

func (f *userForm) Rules(r *web.Request) (validation.Rules, error) {
	user, err := model.FromRoute[User](r)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[User]().Ignore(user)),
	), err
}

func updateUser(r *web.Request) *web.Response {
	form, err := r.Validate[userForm]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[User](r)
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{"name": form.Name, "email": form.Email}
	if user.ID != r.User[User]().ID { // so that there is always an admin
		values["admin"] = form.Admin
	}
	if err := model.Update(r, &user, values); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("users.index").With("success", user.Name+" is saved.")
}

// deleteUser allows admins to delete everybody but themselves.
func deleteUser(target User) auth.Ability[User] {
	return func(_ context.Context, user *User) error { return auth.Allow(user.Admin && user.ID != target.ID) }
}

func destroyUser(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manageApp); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[User](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, deleteUser(user)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("users.index").With("success", user.Name+" is deleted.")
}
