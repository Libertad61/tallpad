package main

import "net/http"

func (app *app) routes() http.Handler {
	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir("/home/jm61/go/src/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))
	mux.HandleFunc("GET /", app.homeHandler)
	//mux.HandleFunc("GET /posts/create", app.createPost)
	mux.Handle("GET /posts/create", app.requireAuth(http.HandlerFunc(app.createPost)))
	mux.Handle("POST /posts/create", app.requireAuth(http.HandlerFunc(app.storePost)))
	mux.HandleFunc("GET /users/register", app.getRegister)
	mux.HandleFunc("GET /users/login", app.getLogin)
	mux.HandleFunc("POST /users/register", app.storeRegister)
	mux.HandleFunc("POST /users/login", app.storeLogin)
	mux.HandleFunc("POST /users/logout", app.storeLogout)
	return app.authenticate(mux)
}
