package sqlite

import (
	"database/sql"
	"log"
	"tallpad/internal/models"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserModel struct {
	DB *sql.DB
}

func (m *UserModel) InsertUser(name, email, password string) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}
	stmt := `insert into users (name, email, password, createdAt) values(?,?,?,?)`
	_, err = m.DB.Exec(stmt, name, email, passwordHash, time.Now())
	if err != nil {
		return err
	}
	return nil
}

func (m *UserModel) Authenticate(email, password string) (int, error) {
	var id int
	var passwordHash []byte
	stmt := `select id, password from users where email = ?`
	row := m.DB.QueryRow(stmt, email)
	err := row.Scan(&id, &passwordHash)
	if err != nil {
		return 0, err
	}
	err = bcrypt.CompareHashAndPassword(passwordHash, []byte(password))
	if err != nil {
		return 0, err
	}
	log.Println("User ID is :", id)
	return id, nil
}

func (m *UserModel) Find(id int) (models.User, error) {
	var u models.User
	stmt := `select id,name,email,password from users where id = ?`
	row := m.DB.QueryRow(stmt, id)
	err := row.Scan(&u.Id, &u.Name, &u.Email, &u.Password)
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}
