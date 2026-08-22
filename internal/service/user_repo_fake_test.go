package service

import (
	"errors"
	"testing"

	"github.com/Projets-Dev-Commun/Mice-server/internal/utils"
)

// fakeUserRepo is a false repository.UserRepo implementation for tests
type fakeUserRepo struct {
	// data store in memory instead of the DB
	users map[string]string
}

// Create implements [repository.UserRepo].
func (f *fakeUserRepo) Create(u utils.User) error {
	panic("unimplemented")
}

// DeleteById implements [repository.UserRepo].
func (f *fakeUserRepo) DeleteById(id string) error {
	panic("unimplemented")
}

// FindByUsername implements [repository.UserRepo].
func (f *fakeUserRepo) FindByUsername(username string) (*utils.User, error) {
	panic("unimplemented")
}

// Implémentation de l'interface UserRepo
func (f *fakeUserRepo) GetPublicKeyByUsername(user string) (string, error) {
	// Simulation of DB logique
	key, exists := f.users[user]
	if !exists {
		return "", errors.New("public key not found")
	}
	return key, nil
}

// Helper to create a fake repo with test data
func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		users: map[string]string{
			"alice": "pub_key_alice_123",
			"bob":   "pub_key_bob_456",
		},
	}
}

// --------------------------------------------------------------------------//
//
//	Tests
//
// --------------------------------------------------------------------------//
// TestGetUserPublicKey_Success to test if user exists
func TestGetUserPublicKey_Success(t *testing.T) {
	fakeRepo := newFakeUserRepo()
	svc := NewUserService(fakeRepo)
	expectedKey := "pub_key_alice_123"

	result, err := svc.GetUserPublicKey("alice")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result != expectedKey {
		t.Errorf("Expected key %s, got %s", expectedKey, result)
	}
}

// TestGetUserPublicKey_NotFound to test if user does not exist
func TestGetUserPublicKey_NotFound(t *testing.T) {
	fakeRepo := newFakeUserRepo()
	svc := NewUserService(fakeRepo)

	result, err := svc.GetUserPublicKey("unknown_user")

	if err == nil {
		t.Error("Expected error 'public key not found', got nil")
	}
	if result != "" {
		t.Errorf("Expected empty string, got %s", result)
	}

	if err.Error() != "public key not found" {
		t.Errorf("Expected error message 'public key not found', got '%s'", err.Error())
	}
}

// TestGetUserPublicKey_EmptyUsername to test data input validation
func TestGetUserPublicKey_EmptyUsername(t *testing.T) {
	fakeRepo := newFakeUserRepo()
	svc := NewUserService(fakeRepo)

	result, err := svc.GetUserPublicKey("")

	if err == nil {
		t.Error("Expected error for empty username, got nil")
	}
	if result != "" {
		t.Errorf("Expected empty result, got %s", result)
	}
	if err.Error() != "username cannot be empty" {
		t.Errorf("Expected error 'username cannot be empty', got '%s'", err.Error())
	}
}
