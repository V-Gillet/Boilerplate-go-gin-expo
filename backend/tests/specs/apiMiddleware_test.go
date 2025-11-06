package specs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/V-gillet/backend/internal/controller"
	"github.com/V-gillet/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestApiKeyMiddlewareOK(t *testing.T) {
	// Set gin to test mode
	gin.SetMode(gin.TestMode)

	// Set api key env variable
	os.Setenv("API_KEY", "MY_SECRET_API_KEY")

	// Create a new gin engine
	router := gin.New()

	// Initialize controller
	c := controller.NewBaseController(&gorm.DB{})

	// Add middleware and route
	router.Use(middleware.ApiKeyMiddleware())
	router.GET("/health", c.HealthCheck)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	req.Header.Set("X-API-KEY", "MY_SECRET_API_KEY")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK; got %v", w.Code)
	}

	var body struct {
		Message string `json:"message"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &body)
	if err != nil {
		t.Fatalf("error parsing the body. Err: %v", err)
	}
	if body.Message != "I'm alive" {
		t.Errorf("expected response body to be %v; got %v", "I'm alive", body.Message)
	}
}

func TestApiKeyMiddlewareNotOK(t *testing.T) {
	// Set gin to test mode
	gin.SetMode(gin.TestMode)

	// Set wrong api key env variable
	os.Setenv("API_KEY", "WRONG_API_KEY")

	router := gin.New()

	c := controller.NewBaseController(&gorm.DB{})

	router.Use(middleware.ApiKeyMiddleware())
	router.GET("/health", c.HealthCheck)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	req.Header.Set("X-API-KEY", "MY_SECRET")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status Unauthorized; got %v", w.Code)
	}
}
