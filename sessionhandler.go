package main

import (
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "errors"
    "fmt"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"

    "github.com/google/uuid"
)

// ── Constantes ────────────────────────────────────────────────────────────────

const (
    JWTIssuer = "my-go-server"
    JWTAudience = "my-go-client"
    JWTAccessDuration = 15 * time.Minute
    JWTType = "Bearer"
    JWTBearerPrefix = JWTType + " "
    JWTBearerPrefixLen = len(JWTBearerPrefix)
    BcryptCost = bcrypt.DefaultCost
    ConstantTimeSleepDuration = 100 * time.Millisecond
    JTIByteLength = 16
    GinContextKeyClaims = "claims"
)

// ── ECDSA Keys ────────────────────────────────────────────────────────────────

var (
    ecPrivateKey *ecdsa.PrivateKey
    ecPublicKey  *ecdsa.PublicKey
)

func generateOrLoadKeys() error {
    key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
    if err != nil {
        return err
    }
    ecPrivateKey = key
    ecPublicKey = &key.PublicKey
    return nil
}

// ── Claims ────────────────────────────────────────────────────────────────────

type AppClaims struct {
    jwt.RegisteredClaims
    Role Role `json:"role"`
}

// ── Token Generation ───────────────────────────────────────────────────────

func generateJTI() string {
    b := make([]byte, JTIByteLength)
    rand.Read(b)
    return fmt.Sprintf("%x", b)
}

func generateLoginResponse(user User) (LoginResponse, error) {
    now := time.Now()
    claims := AppClaims{
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    JWTIssuer,
            Subject:   user.Username,
            Audience:  jwt.ClaimStrings{JWTAudience},
            ExpiresAt: jwt.NewNumericDate(now.Add(JWTAccessDuration)),
            IssuedAt:  jwt.NewNumericDate(now),
            NotBefore: jwt.NewNumericDate(now),
            ID:        generateJTI(),
        },
        Role: user.Role,
    }
    token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
    signed, err := token.SignedString(ecPrivateKey)
    if err != nil {
        return LoginResponse{}, err
    }
    return LoginResponse{
        AccessToken: signed,
        TokenType:   JWTType,
        ExpiresIn:   int(JWTAccessDuration.Seconds()),
        User:        toUserResponse(user),
    }, nil
}

// ── Token Parsing ──────────────────────────────────────────────────────────

func parseToken(tokenStr string) (*AppClaims, error) {
    token, err := jwt.ParseWithClaims(
        tokenStr,
        &AppClaims{},
        func(t *jwt.Token) (interface{}, error) {
            if _, ok := t.Method.(*jwt.SigningMethodECDSA); !ok {
                return nil, errors.New("unexpected signature algorithm")
            }
            return ecPublicKey, nil
        },
        jwt.WithIssuer(JWTIssuer),
        jwt.WithAudience(JWTAudience),
        jwt.WithExpirationRequired(),
		jwt.WithStrictDecoding(),
    )
    if err != nil || !token.Valid {
        return nil, errors.New("invalid token")
    }
    claims, ok := token.Claims.(*AppClaims)
    if !ok {
        return nil, errors.New("invalid claims")
    }
    return claims, nil
}

// ── Middleware Gin ────────────────────────────────────────────────────────────

// AuthMiddleware check JWT and inject claims in the Gin context.
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if len(authHeader) <= JWTBearerPrefixLen {
			HTTPResponse.Abort(c, HTTPErrUnauthorized.WithDetail("Missing token"))
            return
        }
        tokenStr := authHeader[JWTBearerPrefixLen:]
        claims, err := parseToken(tokenStr)
        if err != nil {
			HTTPResponse.Abort(c, HTTPErrUnauthorized.WithDetail("Invalid token"))
            return
        }
        // Inject claims for next handlers
        c.Set(GinContextKeyClaims, claims)
        c.Next()
    }
}

// GetClaims get claims injected by AuthMiddleware.
func GetClaims(c *gin.Context) (*AppClaims, bool) {
    val, exists := c.Get(GinContextKeyClaims)
    if !exists {
        return nil, false
    }
    claims, ok := val.(*AppClaims)
    return claims, ok
}

// ── Authentication Handlers ───────────────────────────────────────────────

// Checks whether the requester is an admin
func AdminOnly() gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, ok := GetClaims(c)
        if !ok || claims.Role != RoleAdmin {
            HTTPResponse.Abort(c, HTTPErrForbidden)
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
// @Param        body  body      RegisterRequest     true  "User identifiants"
// @Success      200   {object}  HTTPSuccess
// @Failure      400   {object}  HTTPError
// @Failure      409   {object}  HTTPError
// @Failure      500   {object}  HTTPError
// @Router       /register [post]
func RegisterHandler(c *gin.Context) {
    var req RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" {
        HTTPResponse.Fail(c, HTTPErrBadRequest)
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
            Role:     RoleUser,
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

// LoginHandler godoc
//
// @Summary      Authenticate a user
// @Description  Check user identifiants and return a login response
// @Tags         authentication
// @Accept       json
// @Produce      json
// @Param        body  body      LoginRequest   true  "User identifiants"
// @Success      200   {object}  LoginResponse
// @Failure      400   {object}  HTTPError
// @Failure      401   {object}  HTTPError
// @Failure      500   {object}  HTTPError
// @Router       /login [post]
func LoginHandler(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		HTTPResponse.Fail(c, HTTPErrBadRequest)
        return
    }
    user, err := findUserByUsername(req.Username)
    switch {
        case errors.Is(err, ErrNotFound):
            time.Sleep(ConstantTimeSleepDuration)
            HTTPResponse.Fail(c, HTTPErrUnauthorized.WithDetail("Invalid identifiants"))
            return
        case err != nil:
            HTTPResponse.Fail(c, HTTPErrInternalServer)
            return
    }
    if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
        time.Sleep(ConstantTimeSleepDuration)
        HTTPResponse.Fail(c, HTTPErrUnauthorized.WithDetail("Invalid identifiants"))
        return
    }
    response, err := generateLoginResponse(user)
    if err != nil {
		HTTPResponse.Fail(c, HTTPErrInternalServer)
        return
    }
    HTTPResponse.Success(c, HTTPSucOK, response)
}