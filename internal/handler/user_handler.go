package handler

import (
	"net/http"

	"github.com/Projets-Dev-Commun/Mice-server/internal/service"
	"github.com/Projets-Dev-Commun/Mice-server/internal/utils"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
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
	key, err := h.userService.GetUserPublicKey(username)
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
// @Param        body  body      utils.CreateUserRequest  true  "User information"
// @Success      201   {object}  utils.UserResponse
// @Failure      400   {object}  utils.HTTPError
// @Failure      401   {object}  utils.HTTPError
// @Failure      403   {object}  utils.HTTPError
// @Failure      409   {object}  utils.HTTPError
// @Failure      500   {object}  utils.HTTPError
// @Security     BearerAuth
// @Router       /admin/users [post]
func (h *UserHandler) CreateUserHandler(c *gin.Context) {
	var req utils.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HTTPResponse.Fail(c, utils.ErrBadRequest)
		return
	}
	if err := h.userService.Create(req); err != nil {
		utils.HTTPResponse.Fail(c, err)
		return
	}
	utils.HTTPResponse.Success(c, utils.SucCreated)
}
