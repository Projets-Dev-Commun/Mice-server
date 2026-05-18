package main

import (
    "encoding/json"
    "os"
    "sync"
)

// ── Modeles ───────────────────────────────────────────────────────────────────

type User struct {
    Username string `json:"username"`
    Password string `json:"password"` // hash bcrypt
    Role     string `json:"role"`
}

type AuthRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

// ── JSON Files Storage ─────────────────────────────────────────────────────

var mu sync.RWMutex

// Source: https://pkg.go.dev/os#ReadFile
func loadUsers() (map[string]User, error) {
    mu.RLock()
    defer mu.RUnlock()

    users := map[string]User{}
    data, err := os.ReadFile(UsersFilePath)
    if os.IsNotExist(err) {
        return users, nil
    }
    if err != nil {
        return nil, err
    }
    if err := json.Unmarshal(data, &users); err != nil {
        return nil, err
    }
    return users, nil
}

// Source: https://pkg.go.dev/os#WriteFile
func saveUsers(users map[string]User) error {
    mu.Lock()
    defer mu.Unlock()

    data, err := json.MarshalIndent(users, JSONIndentPrefix, JSONIndentSpaces)
    if err != nil {
        return err
    }
    return os.WriteFile(UsersFilePath, data, UsersFileMode)
}