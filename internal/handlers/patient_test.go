package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"agnos/internal/middleware"

	"github.com/gin-gonic/gin"
)

func TestPatientSearchAuth(t *testing.T) {
	// ensure middleware rejects missing token
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("GET", "/api/patient/search?first_name=John", nil)
	c.Request = req

	h := middleware.JWTMiddleware()
	h(c)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestPatientSearchHandler_NoParams(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("GET", "/api/patient/search", nil)
	c.Request = req

	// set hospital id in context to simulate authenticated staff
	c.Set("hospital_id", int64(1))

	// call handler with nil db should return 500 when query run; but we check parameter validation
	searchPatient(c, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
