// Package apierr writes {code, message} error responses.
package apierr

import "github.com/gin-gonic/gin"

// Error is the JSON body of every error response.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Abort ends the request with status and an Error body.
func Abort(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, Error{Code: code, Message: message})
}
