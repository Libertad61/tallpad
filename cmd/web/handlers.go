package main

import (
	"bytes"
	"fmt"
	"net/http"
	"tallpad/internal/models"

	"github.com/gorilla/csrf"
	_ "github.com/gorilla/sessions"
)

func (app *app) render(w http.ResponseWriter, r *http.Request, name string, data map[string]any) {
	t, ok := app.templateCache[name]
	if !ok {
		http.Error(w, "Cannot load page", 500)
		return
	}

	if data == nil {
		data = make(map[string]any)
	}

	user, ok := r.Context().Value("user").(models.User)
	if ok {
		data["User"] = user
	}

	data["csrfField"] = csrf.TemplateField(r)

	buffer := new(bytes.Buffer)
	err := t.Execute(buffer, data)
	if err != nil {
		http.Error(w, "Cannot load page", 500)
		return
	}
	buffer.WriteTo(w)
}

func (app *app) homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	posts, err := app.posts.GetAllPosts()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	count := app.posts.CountPosts()
	data := map[string]any{
		"Posts": posts,
		"Count": count,
		"User":  "",
	}
	app.render(w, r, "home.page.html", data)
}

func (app *app) createPost(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, "createPost.page.html", nil)
}

func (app *app) storePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	err = app.posts.InsertPost(
		r.PostForm.Get("title"),
		r.PostForm.Get("category"),
		r.PostForm.Get("content"),
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

func (app *app) getRegister(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, "register.page.html", nil)
}

func (app *app) getLogin(w http.ResponseWriter, r *http.Request) {

	app.render(w, r, "login.page.html", nil)
}

func (app *app) storeRegister(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	err = app.users.InsertUser(
		r.PostForm.Get("name"),
		r.PostForm.Get("email"),
		r.PostForm.Get("password"),
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/users/login", http.StatusFound)
}
func (app *app) storeLogin(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	id, err := app.users.Authenticate(
		r.PostForm.Get("email"),
		r.PostForm.Get("password"),
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	session, _ := app.store.Get(r, "posty")
	//session, _ := app.session.Get(r, "posty")
	session.Values["userId"] = id
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	//app.AddFlash(r, w, "success", "You have successfully logged in!")
	err = session.Save(r, w)
	http.Redirect(w, r, "/", 302)
}

func (app *app) storeLogout(w http.ResponseWriter, r *http.Request) {
	session, _ := app.store.Get(r, "posty")
	//session, _ := app.session.Get(r, "posty")
	delete(session.Values, "userId")
	session.Options.MaxAge = -1
	err := session.Save(r, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Println("Session deleted")
	http.Redirect(w, r, "/", 302)
}
