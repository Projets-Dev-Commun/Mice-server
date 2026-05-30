package main

import (
	"errors"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

    "github.com/google/uuid"
)

// CreateUserHandler godoc
//
// @Summary      Create a user (JWT required + Admin role)
// @Description  Create a new user with a specific role, reserved for admins
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        body  body      CreateUserRequest  true  "User information"
// @Success      201   {object}  UserResponse
// @Failure      400   {object}  HTTPError
// @Failure      401   {object}  HTTPError
// @Failure      403   {object}  HTTPError
// @Failure      409   {object}  HTTPError
// @Failure      500   {object}  HTTPError
// @Security     BearerAuth
// @Router       /admin/users [post]
func CreateUserHandler(c *gin.Context) {
    var req CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" {
        HTTPResponse.Fail(c, HTTPErrBadRequest)
        return
    }
    if !req.Role.IsValid() {
        HTTPResponse.Fail(c, HTTPErrBadRequest.WithDetail("Invalid role"))
        return
    }
    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), BcryptCost)
    if err != nil {
        HTTPResponse.Fail(c, HTTPErrInternalServer)
        return
    }
    err = AddUser(
		User{
            ID: uuid.New().String(),
        	Username: req.Username,
        	Password: string(hash),
        	Role: req.Role,
    	},
	)
    switch {
        case errors.Is(err, ErrAlreadyExists):
            HTTPResponse.Fail(c, HTTPErrAlreadyExists.WithDetail("User"))
            return
        case err != nil:
            HTTPResponse.Fail(c, HTTPErrInternalServer)
            return
    }
    HTTPResponse.Success(c, HTTPSucCreated.WithDetail("User"))
}