package service

import (
	"errors"
	"sync"

	r "github.com/Projets-Dev-Commun/Mice-server/internal/repository"
	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
)

// UserService define the contract (interface) for the server logic on users
type UserService interface {
	GetUserPublicKey(username string) (string, error)
}

// userServiceImpl is the real structure used
type userServiceImpl struct {
	repo r.UserRepo // Dependance Injection : taking the interface, not the struct
}

// Constructor
func NewUserService(repo r.UserRepo) UserService {
	return &userServiceImpl{repo: repo}
}

// Server logic Implementation
func (s *userServiceImpl) GetUserPublicKey(username string) (string, error) {
	// Logic Validation
	if username == "" {
		return "", errors.New("username cannot be empty")
	}

	// Call to the Repository (via the interface)
	key, err := s.repo.GetPublicKeyByUsername(username)
	if err != nil {
		// TODO: add logging for the error?
		return "", err
	}

	// Check if key is empty to return specific error
	if key == "" {
		return "", errors.New("public key not found")
	}

	return key, nil
}

// ── JSON Files Storage ─────────────────────────────────────────────────────
var mu sync.RWMutex

// Find a user by username
func findUserByUsernameUnsafe(username string, users map[string]u.User) (u.User, bool) {
	for _, u := range users {
		if u.Username == username {
			return u, true
		}
	}
	return u.User{}, false
}

// Add a new user (lock)
func AddUser(user u.User) error {
	mu.Lock()
	defer mu.Unlock()

	users, err := r.ReadUsers()
	if err != nil {
		return err
	}
	if _, exists := findUserByUsernameUnsafe(user.Username, users); exists {
		return u.ErrAlreadyExists
	}
	users[user.ID] = user
	return r.WriteUsers(users)
}

// Find a user by username (lock)
func FindUserByUsername(username string) (u.User, error) {
	mu.RLock()
	defer mu.RUnlock()

	users, err := r.ReadUsers()
	if err != nil {
		return u.User{}, err
	}
	usr, exists := findUserByUsernameUnsafe(username, users)
	if !exists {
		return u.User{}, u.ErrNotFound
	}
	return usr, nil
}

// Get all users (lock)
func getUsers() (map[string]u.User, error) {
	mu.RLock()
	defer mu.RUnlock()
	return r.ReadUsers()
}
