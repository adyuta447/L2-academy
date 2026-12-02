// Package jsend writes the JSend envelope every API response uses.
package jsend

import (
	"github.com/gin-gonic/gin"
)

type envelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
}

type errorEnvelope struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// Success replies {"status":"success","data":data}. A nil data becomes null.
func Success(c *gin.Context, status int, data any) {
	c.AbortWithStatusJSON(status, envelope{Status: "success", Data: data})
}

// Fail replies {"status":"fail","data":data}: validation maps or {message}.
func Fail(c *gin.Context, status int, data any) {
	c.AbortWithStatusJSON(status, envelope{Status: "fail", Data: data})
}

// FailMessage replies a fail with {message}.
func FailMessage(c *gin.Context, status int, msg string) {
	Fail(c, status, gin.H{"message": msg})
}

// FailRedirect replies a fail with {message, redirect} so the client knows where to go next.
func FailRedirect(c *gin.Context, status int, msg, redirect string) {
	Fail(c, status, gin.H{"message": msg, "redirect": redirect})
}

// Error replies {"status":"error","message":msg,"code":code} for server faults. Never put internals in msg.
func Error(c *gin.Context, status int, msg, code string) {
	c.AbortWithStatusJSON(status, errorEnvelope{Status: "error", Message: msg, Code: code})
}
