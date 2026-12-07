package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	store := Store{DB: testDB(t)}
	handler := routes(store)

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		contentType string
		wantStatus int
		wantBody   string
	}{
		{
			name: "home", method: http.MethodGet, path: "/",
			wantStatus: http.StatusOK, wantBody: "Earthquake alerts",
		},
		{
			name: "list subscriptions", method: http.MethodGet, path: "/subscriptions",
			wantStatus: http.StatusOK, wantBody: "Your subscriptions",
		},
		{
			name: "create subscription", method: http.MethodPost, path: "/subscriptions",
			body: url.Values{"geography": {"europe"}, "magnitude": {"4.5"}, "email": {"alerts@example.com"}}.Encode(),
			contentType: "application/x-www-form-urlencoded",
			wantStatus: http.StatusSeeOther,
		},
		{
			name: "unknown path", method: http.MethodGet, path: "/missing",
			wantStatus: http.StatusNotFound,
		},
		{
			name: "unsupported method", method: http.MethodPost, path: "/",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Fatalf("response body does not contain %q: %s", tt.wantBody, rec.Body.String())
			}
		})
	}
}
