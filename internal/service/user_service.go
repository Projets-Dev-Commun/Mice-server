package service

import (
	"errors"
	"mice/server/internal/repository"
)

// UserService define the contract (interface) for the server logic on users
type UserService interface {
	GetUserPublicKey(username string) (string, error)
}

// userServiceImpl is the real structure used
type userServiceImpl struct {
	repo repository.UserRepo // Dependance Injection : taking the interface, not the struct
}

// Constructor
func NewUserService(repo repository.UserRepo) UserService {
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
