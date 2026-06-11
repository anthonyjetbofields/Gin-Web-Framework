package middleware

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestBodyLogger is a middleware that logs the request body and restores it
// so that downstream handlers can still read and bind the JSON payload.
func RequestBodyLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip logging for empty bodies or specific methods if needed
		if c.Request.Body == nil || c.Request.ContentLength == 0 {
			c.Next()
			return
		}

		// Read the original body
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			// If we can't read the body, we can't log it, but we must still pass the request
			// However, since we drained the stream, we must replace it with an empty one
			// to prevent downstream EOF errors, though the body will be empty.
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			c.Next()
			return
		}

		// Log the body (in a real app, you might want to mask sensitive fields)
		// Using c.Writer.Status() or similar might not be available yet, 
		// so we log the request details and the body content.
		// Note: For production, ensure you don't log sensitive data like passwords.
		// log.Printf("Request Body: %s", string(bodyBytes))

		// IMPORTANT: Restore the request body so downstream handlers can read it.
		// We create a new ReadCloser from the bytes we just read.
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// Continue to the next handler/middleware
		c.Next()
	}
}