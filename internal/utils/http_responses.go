package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// HTTPError is used for Swagger documentation only
type HTTPError struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

// HTTPSuccess is used for Swagger documentation only
type HTTPSuccess struct {
	Success string `json:"success,omitempty"`
}

// ── Sentinel errors → HTTP status mapping ────────────────────────────────────

var errToHTTP = map[error]int{
	ErrNotFound:       http.StatusNotFound,
	ErrAlreadyExists:  http.StatusConflict,
	ErrBadRequest:     http.StatusBadRequest,
	ErrForbidden:      http.StatusForbidden,
	ErrUnauthorized:   http.StatusUnauthorized,
	ErrInternalServer: http.StatusInternalServerError,
}

var sucToHTTP = map[success]int{
	SucOK:      http.StatusOK,
	SucCreated: http.StatusCreated,
}

// ── Response bodies ───────────────────────────────────────────────────────────

type errorBody struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

type successBody struct {
	Success string `json:"success,omitempty"`
}

// ── Namespace HTTPResponse ────────────────────────────────────────────────────

type httpresponse struct{}

var HTTPResponse = httpresponse{}

func (httpresponse) Fail(c *gin.Context, err error) {
	code, body := resolveError(err)
	c.JSON(code, body)
}

func (httpresponse) Abort(c *gin.Context, err error) {
	code, body := resolveError(err)
	c.AbortWithStatusJSON(code, body)
}

func (httpresponse) Success(c *gin.Context, suc success, payload ...any) {
	code, ok := sucToHTTP[suc]
	if !ok {
		code = http.StatusOK
	}
	if len(payload) > 0 && payload[0] != nil {
		c.JSON(code, payload[0])
		return
	}
	c.JSON(code, successBody{Success: string(suc)})
}

// ── Internal resolver ─────────────────────────────────────────────────────────

func resolveError(err error) (int, errorBody) {
	code := http.StatusInternalServerError

	for key, value := range errToHTTP {
		if errors.Is(err, key) {
			code = value
			break
		}
	}

	// Simple case : return u.ErrBadRequest
	// Error: "bad request", Detail: ""
	//
	// Wrapped case : return fmt.Errorf("%w: username is required", u.ErrBadRequest)
	// Error: "bad request", Detail: "username is required"
	unwrapped := errors.Unwrap(err)
	if unwrapped != nil {
		return code, errorBody{Error: unwrapped.Error(), Detail: err.Error()}
	}
	return code, errorBody{Error: err.Error()}
}
