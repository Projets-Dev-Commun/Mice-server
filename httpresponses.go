package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

// ── Types ─────────────────────────────────────────────────────────────────────

type HTTPError struct {
    Code   int    `json:"-"`
    Error  string `json:"error"`
    Detail string `json:"detail,omitempty"`
}

func (e HTTPError) WithDetail(detail string) HTTPError {
    e.Detail = detail
    return e
}

type HTTPSuccess struct {
    Code    int    `json:"-"`
    Message string `json:"message,omitempty"`
}

// ── Errors defined ───────────────────────────────────────────────────────

var (
    ErrBadRequest     = HTTPError{Code: http.StatusBadRequest,          Error: "Bad request"}
    ErrInvalidCreds   = HTTPError{Code: http.StatusUnauthorized,        Error: "Invalid credentials"}
    ErrMissingToken   = HTTPError{Code: http.StatusUnauthorized,        Error: "Missing token"}
    ErrInvalidToken   = HTTPError{Code: http.StatusUnauthorized,        Error: "Invalid token"}
    ErrUserExists     = HTTPError{Code: http.StatusConflict,            Error: "User already exists"}
    ErrInternalServer = HTTPError{Code: http.StatusInternalServerError, Error: "Internal server error"}
)

// ── Success defined ─────────────────────────────────────────────────────────

var (
    SucOK          = HTTPSuccess{Code: http.StatusOK}
    SucUserCreated = HTTPSuccess{Code: http.StatusCreated, Message: "User created"}
)

// ── Namespace Response ────────────────────────────────────────────────────────

type response struct{}

var Response = response{}

func (response) Success(c *gin.Context, status HTTPSuccess, payload ...any) {
    if len(payload) > 0 && payload[0] != nil {
        c.JSON(status.Code, payload[0])
    } else if status.Message != "" {
        c.JSON(status.Code, status)
    } else {
        c.Status(status.Code)
    }
}

func (response) Fail(c *gin.Context, err HTTPError, details ...string) {
    if len(details) > 0 {
        c.JSON(err.Code, err.WithDetail(details[0]))
    } else {
        c.JSON(err.Code, err)
    }
}

func (response) Abort(c *gin.Context, err HTTPError, details ...string) {
    if len(details) > 0 {
        c.AbortWithStatusJSON(err.Code, err.WithDetail(details[0]))
    } else {
        c.AbortWithStatusJSON(err.Code, err)
    }
}