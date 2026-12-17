package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/judasangel/user-api/internal/middleware"
	"golang.org/x/time/rate"
)

// TestRateLimit_RejectsRequestsAboveBurst sends 10 quick requests with a burst of 5.
// The first 5 must pass, and at least one of the others must get 429.
func TestRateLimit_RejectsRequestsAboveBurst(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1 request per second, burst of 5
	router := gin.New()
	router.GET("/", middleware.RateLimit(rate.Limit(1), 5), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rejected := 0
	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

		if i < 5 && w.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200 within the burst, got %d", i+1, w.Code)
		}
		if w.Code == http.StatusTooManyRequests {
			rejected++
		}
	}

	if rejected == 0 {
		t.Fatal("expected some requests to be rejected with 429")
	}
}
