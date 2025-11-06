package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/V-gillet/backend/internal/controller"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestIsAlive(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	router := gin.New()
	c := controller.NewBaseController(&gorm.DB{})
	router.GET("/health", c.HealthCheck)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/health", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK; got %v", w.Code)
	}

	var response struct {
		Message string `json:"message"`
	}

	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("error parsing the body. Err: %v", err)
	}

	if response.Message != "I'm alive" {
		t.Errorf("expected message %v; got %v", "I'm alive", response.Message)
	}
}
