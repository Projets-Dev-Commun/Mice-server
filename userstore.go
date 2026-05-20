package main

import (
    "encoding/json"
    "os"
    "sync"
)

const (
    UsersFilePath = "users.json"
    UsersFileMode = 0600
    JSONIndentPrefix = ""
    JSONIndentSpaces = "  "
)

// ── Modeles ───────────────────────────────────────────────────────────────────

type User struct {
    ID       string `json:"id"`
    Username string `json:"username"`
    Password string `json:"password"` // hash bcrypt
    Role     Role `json:"role"`
}

// ── JSON Files Storage ─────────────────────────────────────────────────────

var mu sync.RWMutex

// Find a user by username
func findUserByUsernameUnsafe(username string, users map[string]User) (User, bool) {
    for _, u := range users {
        if u.Username == username {
            return u, true
        }
    }
    return User{}, false
}

// Add a new user (lock)
func AddUser(user User) error {
    mu.Lock()
    defer mu.Unlock()

    users, err := readUsers()
    if err != nil {
        return err
    }
    if _, exists := findUserByUsernameUnsafe(user.Username, users); exists {
        return ErrAlreadyExists
    }
    users[user.ID] = user
    return writeUsers(users)
}

// Find a user by username (lock)
func findUserByUsername(username string) (User, error) {
    mu.RLock()
    defer mu.RUnlock()

    users, err := readUsers()
    if err != nil {
        return User{}, err
    }
    u, exists := findUserByUsernameUnsafe(username, users)
    if !exists {
        return User{}, ErrNotFound
    }
    return u, nil
}

// Read all users
func readUsers() (map[string]User, error) {
    data, err := os.ReadFile(UsersFilePath)
    if os.IsNotExist(err) {
        return map[string]User{}, nil
    }
    if err != nil {
        return nil, err
    }
    users := map[string]User{}
    if err := json.Unmarshal(data, &users); err != nil {
        return nil, err
    }
    return users, nil
}

// Write all users
func writeUsers(users map[string]User) error {
    data, err := json.MarshalIndent(users, JSONIndentPrefix, JSONIndentSpaces)
    if err != nil {
        return err
    }
    return os.WriteFile(UsersFilePath, data, UsersFileMode)
}

// Get all users (lock)
func getUsers() (map[string]User, error) {
    mu.RLock()
    defer mu.RUnlock()
    return readUsers()
}