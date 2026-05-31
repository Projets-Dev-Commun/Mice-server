package repository

import (
	"encoding/json"
	"os"

	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
)

const (
	UsersFilePath    = "users.json"
	UsersFileMode    = 0600
	JSONIndentPrefix = ""
	JSONIndentSpaces = "  "
)

// UserRepo define the contract (Interface) to access user's data
type UserRepo interface {
	// List of methods
	GetPublicKeyByUsername(user string) (string, error)
	//GetPublicKeys()
	//UpdateKeys()
	//RegisterNewKey()
}

// userRepoImpl is the db Connnector
type userRepoImpl struct {
	// to complete with the connector
	// db *sql.DB
}

func NewUserRepo() UserRepo {
	return &userRepoImpl{}
}

// For a given username, return from the user's db the associated public key
func (r *userRepoImpl) GetPublicKeyByUsername(user string) (string, error) {
	return "", nil
}

// Read all users
func ReadUsers() (map[string]u.User, error) {
	data, err := os.ReadFile(UsersFilePath)
	if os.IsNotExist(err) {
		return map[string]u.User{}, nil
	}
	if err != nil {
		return nil, err
	}
	users := map[string]u.User{}
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// Write all users
func WriteUsers(users map[string]u.User) error {
	data, err := json.MarshalIndent(users, JSONIndentPrefix, JSONIndentSpaces)
	if err != nil {
		return err
	}
	return os.WriteFile(UsersFilePath, data, UsersFileMode)
}
