package models

import (
	"time"
)

type Post struct {
	Id                       int
	Title, Category, Content string
	CreatedAt                time.Time
}

type User struct {
	Id                    int
	Name, Email, Password string
}
