package service

import (
	"fmt"

	r "github.com/Projets-Dev-Commun/Mice-server/internal/repository"
	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	BcryptCost = bcrypt.DefaultCost
)

// UserService define the contract (interface) for the server logic on users
type UserService interface {
	GetUserPublicKey(username string) (string, error)
	Register(req u.RegisterRequest) error
	Create(req u.CreateUserRequest) error
	DeleteById(id string) error
	FindByUsername(username string) (*u.User, error)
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
		return "", fmt.Errorf("%w: UserName cannot be empty", u.ErrBadRequest)
	}

	// Call to the Repository (via the interface)
	key, err := s.repo.GetPublicKeyByUsername(username)
	if err != nil {
		// TODO: add logging for the error?
		return "", err
	}

	// Check if key is empty to return specific error
	if key == "" {
		return "", fmt.Errorf("%w: Public key", u.ErrNotFound)
	}

	return key, nil
}

func (s *userServiceImpl) Register(req u.RegisterRequest) error {
	if req.Username == "" {
		return fmt.Errorf("%w: UserName cannot be empty", u.ErrBadRequest)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), BcryptCost)
	if err != nil {
		return err
	}
	return create(s, req.Username, hash, u.RoleUser)
}

func (s *userServiceImpl) Create(req u.CreateUserRequest) error {
	if req.Username == "" {
		return fmt.Errorf("%w: UserName cannot be empty", u.ErrBadRequest)
	}
	if !req.Role.IsValid() {
		return fmt.Errorf("%w: Invalid role", u.ErrBadRequest)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), BcryptCost)
	if err != nil {
		return err
	}
	return create(s, req.Username, hash, req.Role)
}

func create(s *userServiceImpl, newUsername string, newHash []byte, newRole u.Role) error {
	return s.repo.Create(
		u.User{
			ID:       uuid.New().String(),
			Username: newUsername,
			Password: string(newHash),
			Role:     newRole,
		},
	)
}

func (s *userServiceImpl) DeleteById(id string) error {
	return s.repo.DeleteById(id)
}

func (s *userServiceImpl) FindByUsername(username string) (*u.User, error) {
	return s.repo.FindByUsername(username)
}
