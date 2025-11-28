package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"tallpad/internal/sqlite"

	"github.com/gorilla/csrf"
	"github.com/gorilla/sessions"
	_ "github.com/mattn/go-sqlite3"
)

type app struct {
	posts         *sqlite.PostModel
	users         *sqlite.UserModel
	session       *sessions.CookieStore
	templateCache TemplateCache
}

func startDb() *sql.DB {
	db, err := sql.Open("sqlite3", "posts.db")
	if err != nil {
		log.Fatal(err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	sqliteVersion := ""
	err = db.QueryRow("select sqlite_version()").Scan(&sqliteVersion)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	log.Println("SQLite Version:", sqliteVersion)
	log.Println("SQL Drivers installed:", sql.Drivers())
	log.Println("Connected to DB", db.Stats().Idle)
	return db
}

func main() {
	templateCache, err := newTemplateCache()
	if err != nil {
		log.Fatal(err)
	}

	session := sessions.NewCookieStore([]byte("p6ayPdXaHdOR0rZ2jYu5feqKjrwxzeBY"))
	session.Options.HttpOnly = true
	session.Options.SameSite = http.SameSiteLaxMode
	session.Options.MaxAge = 3600 * 1
	CSRF := csrf.Protect(
		[]byte("p6ayPdXaHdOR0rZ2jYu5feqKjrwxzeBY"),
		csrf.TrustedOrigins([]string{
			"localhost:8080",
		}),
	)

	db := startDb()
	app := app{
		posts: &sqlite.PostModel{
			DB: db,
		},
		users: &sqlite.UserModel{
			DB: db,
		},
		session:       session,
		templateCache: templateCache,
	}

	srv := http.Server{
		Addr:    ":8080",
		Handler: CSRF(app.routes()),
	}

	log.Println("Server is listening on http://localhost:8080")
	srv.ListenAndServe()
}
