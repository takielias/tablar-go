package main

import (
	"strconv"
	"time"

	"go.laravel.com/model"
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
