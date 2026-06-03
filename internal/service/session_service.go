package service

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
	"github.com/golang-jwt/jwt/v5"
)

const (
	JWTIssuer                 = "my-go-server"
	JWTAudience               = "my-go-client"
	JWTType                   = "Bearer"
	JWTBearerPrefix           = JWTType + " "
	JWTBearerPrefixLen        = len(JWTBearerPrefix)
	JWTAccessDuration         = 15 * time.Minute
	JTIByteLength             = 16
	ConstantTimeSleepDuration = 100 * time.Millisecond
	GinContextKeyClaims       = "claims"
)

// ── ECDSA Keys ────────────────────────────────────────────────────────────────

var (
	ecPrivateKey *ecdsa.PrivateKey
	ecPublicKey  *ecdsa.PublicKey
)

type SessionService interface {
	RegisterUser(req u.RegisterRequest) error
	LoginUser(req u.LoginRequest) (*u.LoginResponse, error)
	ParseToken(tokenStr string) (*AppClaims, error)
}

type sessionServiceImpl struct {
	userService UserService
}

func NewSessionService(userService UserService) SessionService {
	return &sessionServiceImpl{userService: userService}
}

func generateLoginResponse(user *u.User) (*u.LoginResponse, error) {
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
		return nil, err
	}
	return &u.LoginResponse{
		AccessToken: signed,
		TokenType:   JWTType,
		ExpiresIn:   int(JWTAccessDuration.Seconds()),
		User:        u.ToUserResponse(*user),
	}, nil
}

// ── Claims ────────────────────────────────────────────────────────────────────

type AppClaims struct {
	jwt.RegisteredClaims
	Role u.Role `json:"role"`
}

// ── Token Generation ───────────────────────────────────────────────────────

func generateJTI() string {
	b := make([]byte, JTIByteLength)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func GenerateOrLoadKeys() error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	ecPrivateKey = key
	ecPublicKey = &key.PublicKey
	return nil
}

// ── Token Parsing ──────────────────────────────────────────────────────────

func (s *sessionServiceImpl) ParseToken(tokenStr string) (*AppClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&AppClaims{},
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodECDSA); !ok {
				return nil, fmt.Errorf("%w: Unexpected signature algorithm", u.ErrBadRequest)
			}
			return ecPublicKey, nil
		},
		jwt.WithIssuer(JWTIssuer),
		jwt.WithAudience(JWTAudience),
		jwt.WithExpirationRequired(),
		jwt.WithStrictDecoding(),
	)
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("%w: Invalid token", u.ErrBadRequest)
	}
	claims, ok := token.Claims.(*AppClaims)
	if !ok {
		return nil, fmt.Errorf("%w: Invalid claims", u.ErrBadRequest)
	}
	return claims, nil
}

func (s *sessionServiceImpl) RegisterUser(req u.RegisterRequest) error {
	return s.userService.Register(req)
}

func (s *sessionServiceImpl) LoginUser(req u.LoginRequest) (*u.LoginResponse, error) {
	user, err := s.userService.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, u.ErrNotFound) {
			time.Sleep(ConstantTimeSleepDuration)
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		time.Sleep(ConstantTimeSleepDuration)
		return nil, err
	}
	return generateLoginResponse(user)
}
