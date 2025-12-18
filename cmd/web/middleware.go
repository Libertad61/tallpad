package main

import (
	"context"
	"net/http"
	"tallpad/internal/models"
	"time"
)

func (app *app) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get session, but handle errors properly
		session, err := app.store.Get(r, "posty")
		if err != nil {
			// Malformed cookie or other issue — clear it to be safe
			session.Options.MaxAge = -1 // Delete cookie
			session.Save(r, w)          // Ignore error here; best effort
			next.ServeHTTP(w, r)
			return
		}

		// Check if userId is present and of correct type
		userIDInterface, ok := session.Values["userId"]
		if !ok {
			// No authenticated user
			next.ServeHTTP(w, r)
			return
		}

		userID, ok := userIDInterface.(int)
		if !ok {
			// Invalid type stored — treat as unauthenticated
			next.ServeHTTP(w, r)
			return
		}

		// Load user from database
		user, err := app.users.Find(userID)
		if err != nil {
			// User not found or other error → invalidate session
			delete(session.Values, "userId")
			session.Options.MaxAge = -1 // Delete cookie on client
			session.Save(r, w)          // Best effort

			next.ServeHTTP(w, r)
			return
		}

		// Optional: update last login time (but consider doing this less frequently)
		session.Values["last_login"] = time.Now().Format(time.RFC3339)

		// Save session updates
		if err := session.Save(r, w); err != nil {
			// In production, log this
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Attach authenticated user to context
		ctx := context.WithValue(r.Context(), "user", user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

/* func (app *app) authenticate(next http.Handler) http.Handler {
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
} */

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
