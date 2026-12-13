package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"backwegotemplate"
	"backwegotemplate/db"
	"backwegotemplate/db/generated/sqlc"
)

func TestUserCRUD(t *testing.T) {
	// The noembed build reads migrations relative to the repository root.
	t.Chdir("../..")

	dbConn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		if err := dbConn.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	ctx := t.Context()
	logger := slog.New(slog.DiscardHandler)
	if _, err := db.RunMigrations(ctx, backwegotemplate.MigrationsFS, dbConn, logger); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	queries := sqlc.New(dbConn)
	handler := newRouter(queries, logger)

	initialUsers, err := queries.GetAllUsers(ctx)
	if err != nil {
		t.Fatalf("get initial users: %v", err)
	}

	const createdName = "Alice"
	postUserForm(t, handler, "/users", url.Values{"name": {createdName}})
	users, err := queries.GetAllUsers(ctx)
	if err != nil {
		t.Fatalf("get users: %v", err)
	}
	if len(users) != len(initialUsers)+1 {
		t.Fatalf("user count after create = %d, want %d", len(users), len(initialUsers)+1)
	}
	// GetAllUsers sorts by ID, so the last row is the new user.
	created := users[len(users)-1]
	if created.Name.String != createdName {
		t.Fatalf("created name = %q, want %q", created.Name.String, createdName)
	}

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK {
		t.Fatalf("GET /: status = %d, want %d", page.Code, http.StatusOK)
	}
	if !strings.Contains(page.Body.String(), createdName) {
		t.Fatalf("GET /: page does not show %q", createdName)
	}

	const updatedName = "Bob"
	userPath := fmt.Sprintf("/users/%d", created.ID)
	postUserForm(t, handler, userPath+"/update", url.Values{"name": {updatedName}})
	user, err := queries.GetUser(ctx, created.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.Name.String != updatedName {
		t.Fatalf("updated name = %q, want %q", user.Name.String, updatedName)
	}

	postUserForm(t, handler, userPath+"/delete", nil)
	if _, err := queries.GetUser(ctx, created.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("get deleted user: error = %v, want %v", err, sql.ErrNoRows)
	}
}

func postUserForm(t *testing.T, handler http.Handler, path string, form url.Values) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST %s: status = %d, want %d", path, rec.Code, http.StatusSeeOther)
	}
	if location := rec.Header().Get("Location"); location != "/" {
		t.Fatalf("POST %s: redirect = %q, want /", path, location)
	}
}
