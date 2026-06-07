package repository

import (
	"database/sql"
	"errors"
	"fmt"

	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
)

// UserRepo define the contract (Interface) to access user's data
type UserRepo interface {
	// List of methods
	GetPublicKeyByUsername(username string) (string, error)
	//GetPublicKeys()
	//UpdateKeys()
	//RegisterNewKey()
	Create(u u.User) error
	DeleteById(id string) error
	FindByUsername(username string) (*u.User, error)
}

// userRepoImpl is the db Connnector
type userRepoImpl struct {
	// to complete with the connector
	db *sql.DB
}

func NewUserRepo(db *sql.DB) UserRepo {
	return &userRepoImpl{db: db}
}

// For a given username, return from the user's db the associated public key
func (r *userRepoImpl) GetPublicKeyByUsername(username string) (string, error) {
	return "", nil
}

func (r *userRepoImpl) Create(user u.User) error {
	_, err := r.db.Exec(
		`INSERT INTO users (id, username, password, role) VALUES (?, ?, ?, ?)`,
		user.ID, user.Username, user.Password, string(user.Role),
	)
	return err
}

func (r *userRepoImpl) DeleteById(id string) error {
	if id == "" {
		return fmt.Errorf("%w: Id cannot be empty", u.ErrBadRequest)
	}
	_, err := r.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}

func (r *userRepoImpl) FindByUsername(username string) (*u.User, error) {
	if username == "" {
		return nil, fmt.Errorf("%w: UserName cannot be empty", u.ErrBadRequest)
	}
	row := r.db.QueryRow(
		`SELECT id, username, password, role FROM users WHERE username = ?`,
		username,
	)
	var user u.User
	var role string
	if err := row.Scan(&user.ID, &user.Username, &user.Password, &role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: User not found", u.ErrNotFound)
		}
		return nil, err
	}
	user.Role = u.Role(role)
	return &user, nil
}
