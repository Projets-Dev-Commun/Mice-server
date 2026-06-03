package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"

	s "github.com/Projets-Dev-Commun/Mice-server/internal/service"
	"github.com/Projets-Dev-Commun/Mice-server/internal/utils"
)

type SessionHandler struct {
	sessionService s.SessionService
}

func NewSessionHandler(sessionService s.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: sessionService}
}

// GetClaims get claims injected by AuthMiddleware.
func (h *SessionHandler) getClaims(c *gin.Context) (*s.AppClaims, bool) {
	val, exists := c.Get(s.GinContextKeyClaims)
	if !exists {
		return nil, false
	}
	claims, ok := val.(*s.AppClaims)
	return claims, ok
}

// ── Middleware Gin ────────────────────────────────────────────────────────────

// AuthMiddleware check JWT and inject claims in the Gin context.
func (h *SessionHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) <= s.JWTBearerPrefixLen {
			utils.HTTPResponse.Abort(c, fmt.Errorf("%w: Missing token", utils.ErrUnauthorized))
			return
		}
		tokenStr := authHeader[s.JWTBearerPrefixLen:]
		claims, err := h.sessionService.ParseToken(tokenStr)
		if err != nil {
			utils.HTTPResponse.Abort(c, err)
			return
		}
		// Inject claims for next handlers
		c.Set(s.GinContextKeyClaims, claims)
		c.Next()
	}
}

// ── Authentication Handlers ───────────────────────────────────────────────

// Checks whether the requester is an admin
func (h *SessionHandler) AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := h.getClaims(c)
		if !ok {
			utils.HTTPResponse.Abort(c, utils.ErrForbidden)
			return
		}
		if claims.Role != utils.RoleAdmin {
			utils.HTTPResponse.Abort(c, fmt.Errorf("%w: Impossible action with your role", utils.ErrForbidden))
			return
		}
		c.Next()
	}
}

// RegisterHandler godoc
//
// @Summary      Register a new user
// @Description  Register a new user with username and password
// @Tags         authentication
// @Accept       json
// @Produce      json
// @Param        body  body      utils.RegisterRequest     true  "User identifiants"
// @Success      200   {object}  utils.HTTPSuccess
// @Failure      400   {object}  utils.HTTPError
// @Failure      409   {object}  utils.HTTPError
// @Failure      500   {object}  utils.HTTPError
// @Router       /register [post]
func (h *SessionHandler) RegisterHandler(c *gin.Context) {
	var req utils.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HTTPResponse.Fail(c, utils.ErrBadRequest)
		return
	}
	if err := h.sessionService.RegisterUser(req); err != nil {
		utils.HTTPResponse.Fail(c, err)
		return
	}
	utils.HTTPResponse.Success(c, utils.SucCreated)
}

// LoginHandler godoc
//
// @Summary      Authenticate a user
// @Description  Check user identifiants and return a login response
// @Tags         authentication
// @Accept       json
// @Produce      json
// @Param        body  body      utils.LoginRequest   true  "User identifiants"
// @Success      200   {object}  utils.LoginResponse
// @Failure      400   {object}  utils.HTTPError
// @Failure      401   {object}  utils.HTTPError
// @Failure      500   {object}  utils.HTTPError
// @Router       /login [post]
func (h *SessionHandler) LoginHandler(c *gin.Context) {
	var req utils.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HTTPResponse.Fail(c, utils.ErrBadRequest)
		return
	}
	response, err := h.sessionService.LoginUser(req)
	if err != nil {
		utils.HTTPResponse.Fail(c, err)
		return
	}
	utils.HTTPResponse.Success(c, utils.SucOK, *response)
}
