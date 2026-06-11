package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestLoggerMiddleware_DoesNotDrainBody(t *testing.T) {
	r := gin.New()
	r.Use(RequestBodyLogger())

	type TestPayload struct {
		Message string `json:"message"`
	}

	r.POST("/test", func(c *gin.Context) {
		var payload TestPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "success", "message": payload.Message})
	})

	body := `{"message":"hello world"}`
	req, _ := http.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"success"`)
	assert.Contains(t, w.Body.String(), `"message":"hello world"`)
}

func TestLoggerMiddleware_HandlesEmptyBody(t *testing.T) {
	r := gin.New()
	r.Use(RequestBodyLogger())

	r.POST("/test", func(c *gin.Context) {
		body, _ := c.GetRawData()
		c.JSON(http.StatusOK, gin.H{"status": "success", "body_len": len(body)})
	})

	req, _ := http.NewRequest(http.MethodPost, "/test", bytes.NewBuffer([]byte{}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"success"`)
	assert.Contains(t, w.Body.String(), `"body_len":0`)
}
