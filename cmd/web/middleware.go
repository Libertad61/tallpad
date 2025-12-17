package main

import (
	"context"
	"net/http"
	"tallpad/internal/models"
	"time"
)

func (app *app) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := app.store.Get(r, "posty")
		//session, _ := app.session.Get(r, "posty")

		userId, ok := session.Values["userId"].(int)
		session.Values["last_login"] = time.Now().Format(time.RFC3339)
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
		if !ok {
			http.Error(w, "Unauthorized.", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
