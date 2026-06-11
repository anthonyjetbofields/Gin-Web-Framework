package middleware

import (
	"bytes"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequestBodyLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
				return
			}
			c.Request.Body.Close()

			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			log.Printf("Request Body: %s", string(bodyBytes))
		}

		c.Next()
	}
}
