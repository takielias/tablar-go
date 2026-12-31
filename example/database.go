package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

var migrations = []db.Migration{{Name: "2026_12_29_000000_create_users_table", Run: createUsersTable}}

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Boolean("admin")
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}

var seeders = []laravel.Seeder{{Name: "users", Run: seedUsers}}

// seedUsers creates an admin, a member and 45 more members. The password of
// each is "password".
func seedUsers(ctx context.Context) error {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}
	users := []User{
		{Name: "Grace Hopper", Email: "grace@example.com", Admin: true},
		{Name: "Ada Lovelace", Email: "ada@example.com"},
	}
	for _, last := range []string{"Rahman", "Silva", "Novak"} {
		for _, first := range strings.Fields("Amina Ben Chloe Daniel Elif Farid Greta Hugo Ines Jamal Kavya Lucas Mira Nadia Omar") {
			users = append(users, User{Name: first + " " + last, Email: strings.ToLower(fmt.Sprintf("%s.%s@example.com", first, last))})
		}
	}
	for i := range users {
		users[i].Password = password
		users[i].CreatedAt = time.Now().AddDate(0, 0, -3*(len(users)-i))
	}

	return model.InsertMany(ctx, users)
}
