package main

import (
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "errors"
    "fmt"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

// ── Constantes ────────────────────────────────────────────────────────────────

const (
    JWTIssuer             = "my-go-server"
    JWTAudience           = "my-go-client"
    JWTAccessDuration     = 15 * time.Minute
    JWTBearerPrefix       = "Bearer "
    JWTBearerPrefixLen    = len(JWTBearerPrefix)
    BcryptCost            = bcrypt.DefaultCost
    ConstantTimeSleepDuration = 100 * time.Millisecond
    JTIByteLength         = 16
    UsersFilePath         = "users.json"
    UsersFileMode         = 0600
    JSONIndentPrefix      = ""
    JSONIndentSpaces      = "  "
)

// ── ECDSA Keys ────────────────────────────────────────────────────────────────

var (
    ecPrivateKey *ecdsa.PrivateKey
    ecPublicKey  *ecdsa.PublicKey
)

// Source: https://pkg.go.dev/crypto/ecdsa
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

// Source: https://pkg.go.dev/github.com/golang-jwt/jwt/v5#RegisteredClaims
type AppClaims struct {
    jwt.RegisteredClaims
    Role string `json:"role"`
}

// context key Gin to give the handler claims
const GinContextKeyClaims = "claims"

// ── Token Generation ───────────────────────────────────────────────────────

func generateJTI() string {
    b := make([]byte, JTIByteLength)
    rand.Read(b)
    return fmt.Sprintf("%x", b)
}

// Source: https://pkg.go.dev/github.com/golang-jwt/jwt/v5#NewWithClaims
func generateToken(username, role string) (string, error) {
    now := time.Now()
    claims := AppClaims{
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    JWTIssuer,
            Subject:   username,
            Audience:  jwt.ClaimStrings{JWTAudience},
            ExpiresAt: jwt.NewNumericDate(now.Add(JWTAccessDuration)),
            IssuedAt:  jwt.NewNumericDate(now),
            NotBefore: jwt.NewNumericDate(now),
            ID:        generateJTI(),
        },
        Role: role,
    }
    token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
    return token.SignedString(ecPrivateKey)
}

// ── Token Parsing ──────────────────────────────────────────────────────────

// Source: https://pkg.go.dev/github.com/golang-jwt/jwt/v5#ParseWithClaims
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
// Source: https://pkg.go.dev/github.com/gin-gonic/gin#Context.Set
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if len(authHeader) <= JWTBearerPrefixLen {
			Response.Abort(c, ErrMissingToken)
            return
        }
        tokenStr := authHeader[JWTBearerPrefixLen:]

        claims, err := parseToken(tokenStr)
        if err != nil {
			Response.Abort(c, ErrInvalidToken)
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

// Source: https://pkg.go.dev/github.com/gin-gonic/gin#Context.ShouldBindJSON
func LoginHandler(c *gin.Context) {
    var req AuthRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		Response.Fail(c, ErrBadRequest)
        return
    }

    users, err := loadUsers()
    if err != nil {
		Response.Fail(c, ErrInternalServer)
        return
    }

    user, exists := users[req.Username]
    // Source: https://pkg.go.dev/golang.org/x/crypto/bcrypt#CompareHashAndPassword
    if !exists || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
        time.Sleep(ConstantTimeSleepDuration) // anti timing-attack
		Response.Fail(c, ErrInvalidCreds)
        return
    }

    token, err := generateToken(user.Username, user.Role)
    if err != nil {
		Response.Fail(c, ErrInternalServer)
        return
    }

    c.JSON(http.StatusOK, gin.H{"token": token})
}

func RegisterHandler(c *gin.Context) {
    var req AuthRequest
    if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" {
		Response.Fail(c, ErrBadRequest)
        return
    }

    users, err := loadUsers()
    if err != nil {
		Response.Fail(c, ErrInternalServer)
        return
    }
    if _, exists := users[req.Username]; exists {
		Response.Fail(c, ErrUserExists)
        return
    }

    // Source: https://pkg.go.dev/golang.org/x/crypto/bcrypt#GenerateFromPassword
    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), BcryptCost)
    if err != nil {
		Response.Fail(c, ErrInternalServer)
        return
    }

    users[req.Username] = User{Username: req.Username, Password: string(hash), Role: "user"}
    if err := saveUsers(users); err != nil {
		Response.Fail(c, ErrInternalServer)
        return
    }

	Response.Success(c, SucUserCreated)
}