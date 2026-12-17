package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":13320`) ||
		!strings.Contains(rec.Body.String(), `"agente":"ara1332"`) {
		t.Fatal(rec.Body.String())
	}
}

func TestPageAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1332") {
		t.Fatal("page")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "The Ink Blue Library") ||
		!strings.Contains(rec.Body.String(), `"duplicate_count":1`) {
		t.Fatal(rec.Body.String())
	}
}

func TestCatalogEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	body := `{"records":[{"id":"x1","title":"T","author":"A B","year":2000,"genre":"novel","language":"en","pages":10,"isbn":"9780306406157","subjects":["s"]}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/catalog", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"complete"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/catalog", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/catalog", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET on POST endpoint should 405")
	}
}
