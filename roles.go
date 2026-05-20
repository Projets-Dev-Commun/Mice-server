package main


type Role string
const (
    RoleUser  Role = "user"
    RoleAdmin Role = "admin"
)

// Check if role is known
func (r Role) IsValid() bool {
    switch r {
    case RoleUser, RoleAdmin:
        return true
    }
    return false
}