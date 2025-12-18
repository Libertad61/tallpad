package models

import (
	"time"
)

type Post struct {
	Id                       int
	UserId                   int
	Title, Category, Content string
	CreatedAt                time.Time
	Author_name              string
}

type User struct {
	Id                    int
	Name, Email, Password string
	CreatedAt             time.Time
}
