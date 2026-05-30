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
    Success string `json:"success,omitempty"`
    Detail string `json:"detail,omitempty"`
}

func (e HTTPSuccess) WithDetail(message string) HTTPSuccess {
    e.Detail = message
    return e
}

// ── Errors defined ───────────────────────────────────────────────────────

var (
    HTTPErrBadRequest     = HTTPError{Code: http.StatusBadRequest,          Error: "Bad request"}
    HTTPErrUnauthorized   = HTTPError{Code: http.StatusUnauthorized,        Error: "Unauthorized"}
    HTTPErrAlreadyExists  = HTTPError{Code: http.StatusConflict,            Error: "Already exists"}
    HTTPErrInternalServer = HTTPError{Code: http.StatusInternalServerError, Error: "Internal server error"}
    HTTPErrForbidden      = HTTPError{Code: http.StatusForbidden,           Error: "Forbidden"}
)

// ── Success defined ─────────────────────────────────────────────────────────

var (
    HTTPSucOK             = HTTPSuccess{Code: http.StatusOK}
    HTTPSucCreated        = HTTPSuccess{Code: http.StatusCreated,           Success: "Created"}
)

// ── Namespace HTTPResponse ────────────────────────────────────────────────────────

type httpresponse struct{}
var HTTPResponse = httpresponse{}

func (httpresponse) Success(c *gin.Context, status HTTPSuccess, payload ...any) {
    if len(payload) > 0 && payload[0] != nil {
        c.JSON(status.Code, payload[0])
    } else if status.Success != "" {
        c.JSON(status.Code, status)
    } else {
        c.Status(status.Code)
    }
}

func (httpresponse) Fail(c *gin.Context, err HTTPError) {
    c.JSON(err.Code, err)
}

func (httpresponse) Abort(c *gin.Context, err HTTPError) {
    c.AbortWithStatusJSON(err.Code, err)
}