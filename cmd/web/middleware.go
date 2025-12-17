package main

import (
	"context"
	"fmt"
	"net/http"
	"tallpad/internal/models"
	"time"
)

func (app *app) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := app.store.Get(r, "posty")
		userId, ok := session.Values["userId"].(int)
		session.Values["last_login"] = time.Now().Format(time.RFC3339)
		if err := session.Save(r, w); err != nil {
			// Log this in production
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		user, err := app.users.Find(userId)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), "user", user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (app *app) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := r.Context().Value("user").(models.User)
		fmt.Println(r.Context().Value("user"))
		if !ok {
			http.Error(w, "Unauthorized.", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
