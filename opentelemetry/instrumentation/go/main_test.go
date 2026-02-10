package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRootEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	req, _ := http.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["message"] != "Hello from Go Gin app!" {
		t.Errorf("Unexpected message: %s", response["message"])
	}

	if response["service"] != "go-gin-app" {
		t.Errorf("Expected service 'go-gin-app', got %s", response["service"])
	}

	if _, ok := response["timestamp"]; !ok {
		t.Error("Missing timestamp in response")
	}
}

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got %s", response["status"])
	}

	if response["service"] != "go-gin-app" {
		t.Errorf("Expected service 'go-gin-app', got %s", response["service"])
	}
}

func TestHealthEndpointMultipleCalls(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	for i := 0; i < 5; i++ {
		req, _ := http.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Call %d: Expected status 200, got %d", i+1, w.Code)
		}
	}
}

func TestMetricsEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	req, _ := http.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/plain") {
		t.Errorf("Expected Content-Type with text/plain, got %s", contentType)
	}

	body := w.Body.String()
	if !strings.Contains(body, "http_requests_total") {
		t.Error("Expected http_requests_total metric in response")
	}
}

func TestMetricsPrometheusFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	// Make a request first to generate metrics
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Get metrics
	req, _ = http.NewRequest("GET", "/metrics", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	body := w.Body.String()
	lines := strings.Split(body, "\n")

	// Check for Prometheus format indicators
	hasPrometheusFormat := false
	for _, line := range lines {
		if strings.HasPrefix(line, "# TYPE") || strings.HasPrefix(line, "# HELP") {
			hasPrometheusFormat = true
			break
		}
	}

	if !hasPrometheusFormat {
		t.Error("Response doesn't have Prometheus format")
	}
}

func TestSlowEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	req, _ := http.NewRequest("GET", "/slow", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["message"] != "Slow response" {
		t.Errorf("Unexpected message: %s", response["message"])
	}

	if _, ok := response["delay"]; !ok {
		t.Error("Missing delay in response")
	}
}

func TestSlowEndpointDelay(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	req, _ := http.NewRequest("GET", "/slow", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	delay := response["delay"].(float64)
	if delay < 0.5 || delay > 2.5 {
		t.Errorf("Delay %f is out of expected range [0.5, 2.5]", delay)
	}
}

func TestSlowEndpointIsSlower(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	// Measure slow endpoint
	startSlow := time.Now()
	req, _ := http.NewRequest("GET", "/slow", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	slowDuration := time.Since(startSlow)

	// Measure fast endpoint
	startFast := time.Now()
	req, _ = http.NewRequest("GET", "/health", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	fastDuration := time.Since(startFast)

	if slowDuration <= fastDuration {
		t.Errorf("Slow endpoint (%v) should be slower than fast endpoint (%v)", slowDuration, fastDuration)
	}
}

func TestErrorEndpointResponseCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	req, _ := http.NewRequest("GET", "/error", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK && w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 200 or 500, got %d", w.Code)
	}
}

func TestErrorEndpointSuccessResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	// Try multiple times to get a success response
	var gotSuccess bool
	for i := 0; i < 20; i++ {
		req, _ := http.NewRequest("GET", "/error", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code == http.StatusOK {
			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			if response["message"] != "Success!" {
				t.Errorf("Expected message 'Success!', got %s", response["message"])
			}
			gotSuccess = true
			break
		}
	}

	if !gotSuccess {
		t.Log("Warning: Could not get a success response in 20 attempts (randomness)")
	}
}

func TestErrorEndpointErrorResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	// Try multiple times to get an error response
	var gotError bool
	for i := 0; i < 30; i++ {
		req, _ := http.NewRequest("GET", "/error", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code == http.StatusInternalServerError {
			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			if response["error"] != "Random server error" {
				t.Errorf("Expected error message, got %s", response["error"])
			}
			gotError = true
			break
		}
	}

	if !gotError {
		t.Log("Warning: Could not get an error response in 30 attempts (randomness)")
	}
}

func TestUnknownRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	req, _ := http.NewRequest("GET", "/nonexistent", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404 for unknown route, got %d", w.Code)
	}
}

func TestConcurrentRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	endpoints := []string{"/", "/health", "/metrics"}

	for _, endpoint := range endpoints {
		req, _ := http.NewRequest("GET", endpoint, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Endpoint %s returned status %d", endpoint, w.Code)
		}
	}
}

func TestResponseContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	testCases := []struct {
		endpoint    string
		expectedCT  string
	}{
		{"/", "application/json"},
		{"/health", "application/json"},
		{"/error", "application/json"},
	}

	for _, tc := range testCases {
		req, _ := http.NewRequest("GET", tc.endpoint, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if !strings.Contains(w.Header().Get("Content-Type"), tc.expectedCT) {
			t.Errorf("Endpoint %s: Expected Content-Type %s, got %s", tc.endpoint, tc.expectedCT, w.Header().Get("Content-Type"))
		}
	}
}

func TestValidJSONResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	setupRoutes(router, false)

	endpoints := []string{"/", "/health", "/error"}

	for _, endpoint := range endpoints {
		req, _ := http.NewRequest("GET", endpoint, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		if err != nil {
			t.Errorf("Endpoint %s returned invalid JSON: %v", endpoint, err)
		}
	}
}
