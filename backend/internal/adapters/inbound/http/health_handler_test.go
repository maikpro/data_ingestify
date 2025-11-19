package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealth(t *testing.T) {
	expectedBody := "Ok"
	gin.SetMode(gin.TestMode)

	t.Run("TestHealth for Ok status", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		Health(c)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		if w.Body.String() != expectedBody {
			t.Errorf("expected body '%s', got '%s'", expectedBody, w.Body.String())
		}
	})
}
