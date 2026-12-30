package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go-travel/internal/middleware"
	"go-travel/internal/service"
)

func newFeaturesTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")
	mw := middleware.NewAuthMiddleware([]byte("test-secret"), nil)
	NewFeaturesHandler(service.NewFeaturesService(nil, nil)).RegisterRoutes(api, mw)
	// Mimic TicketHandler's parameter route to make sure /tickets/calendar is
	// matched as a static route and not swallowed by /tickets/:id.
	api.GET("/tickets/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"id": c.Param("id")}})
	})
	return r
}

func TestFeaturesRoutesAndValidation(t *testing.T) {
	r := newFeaturesTestRouter()

	// Calendar must be reachable and validate its query without auth.
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/tickets/calendar?month=2026-13", nil))
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "month") {
		t.Fatalf("calendar bad month: status=%d body=%s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/tickets/calendar?from=2026-01-01&to=2026-01-05&type=spaceship", nil))
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "type") {
		t.Fatalf("calendar bad type: status=%d body=%s", w.Code, w.Body.String())
	}

	// Existing parameter route still works.
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/tickets/abc", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"abc"`) {
		t.Fatalf("ticket id route: status=%d body=%s", w.Code, w.Body.String())
	}

	// User features require auth.
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/favorites"},
		{http.MethodPost, "/api/v1/favorites"},
		{http.MethodDelete, "/api/v1/favorites/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/price-alerts"},
		{http.MethodPost, "/api/v1/price-alerts"},
		{http.MethodPost, "/api/v1/price-alerts/11111111-1111-1111-1111-111111111111/check"},
	} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s: status=%d, want 401", tc.method, tc.path, w.Code)
		}
	}

	// Admin-only endpoint rejects unauthenticated callers.
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/admin/price-alerts/check", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("admin check: status=%d, want 401", w.Code)
	}
}
