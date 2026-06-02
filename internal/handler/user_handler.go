package handler

import (
	"errors"
	"net/http"

	"github.com/Projets-Dev-Commun/Mice-server/internal/service"
	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetPublicKeyByUsername manage the GET /users/{username}/public-key route
func (h *UserHandler) GetPublicKeyByUsername(c *gin.Context) {
	// Extract URL data
	username := c.Param("username")

	if username == "" {
		// error handled by gin
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "username parameter is required",
		})
		return
	}

	// Call user service
	key, err := h.svc.GetUserPublicKey(username)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// JSON answer
	c.JSON(http.StatusOK, gin.H{
		"username":   username,
		"public_key": key,
	})
}

// CreateUserHandler godoc
//
// @Summary      Create a user (JWT required + Admin role)
// @Description  Create a new user with a specific role, reserved for admins
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        body  body      u.CreateUserRequest  true  "User information"
// @Success      201   {object}  u.UserResponse
// @Failure      400   {object}  u.HTTPError
// @Failure      401   {object}  u.HTTPError
// @Failure      403   {object}  u.HTTPError
// @Failure      409   {object}  u.HTTPError
// @Failure      500   {object}  u.HTTPError
// @Security     BearerAuth
// @Router       /admin/users [post]
func CreateUserHandler(c *gin.Context) {
	var req u.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" {
		u.HTTPResponse.Fail(c, u.HTTPErrBadRequest)
		return
	}
	if !req.Role.IsValid() {
		u.HTTPResponse.Fail(c, u.HTTPErrBadRequest.WithDetail("Invalid role"))
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), BcryptCost)
	if err != nil {
		u.HTTPResponse.Fail(c, u.HTTPErrInternalServer)
		return
	}
	err = service.AddUser(
		u.User{
			ID:       uuid.New().String(),
			Username: req.Username,
			Password: string(hash),
			Role:     req.Role,
		},
	)
	switch {
	case errors.Is(err, u.ErrAlreadyExists):
		u.HTTPResponse.Fail(c, u.HTTPErrAlreadyExists.WithDetail("User"))
		return
	case err != nil:
		u.HTTPResponse.Fail(c, u.HTTPErrInternalServer)
		return
	}
	u.HTTPResponse.Success(c, u.HTTPSucCreated.WithDetail("User"))
}
