package utils

// ── Register / Login ───────────────────────────────────────────────────────

// Register information
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login information
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login information ( Contains attributes compliant with the standard OAuth2 format )
type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int          `json:"expires_in"`
	RefreshToken string       `json:"refresh_token,omitempty"`
	User         UserResponse `json:"user"`
}

// ── User ───────────────────────────────────────────────────────

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"` // hash bcrypt
	Role     Role   `json:"role"`
}

// User information
type UserResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     Role   `json:"role"`
}

type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     Role   `json:"role"`
}

// User (Model) → UserResponse (DTO)
func ToUserResponse(u User) UserResponse {
	return UserResponse{
		ID:       u.ID,
		Username: u.Username,
		Role:     u.Role,
	}
}

// map[string]User (Model) → map[string]UserResponse (DTO)
func toUsersResponse(us map[string]User) map[string]UserResponse {
	result := make(map[string]UserResponse, len(us))
	for k, u := range us {
		result[k] = ToUserResponse(u)
	}
	return result
}

// ── Message ────────────────────────────────────────────────────

type Message struct {
	ID      string `json:"id"`
	Source  string `json:"source"`
	Target  string `json:"target"`
	Message string `json:"message"`
}
