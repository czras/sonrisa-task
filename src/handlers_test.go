package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestListSubscriptionsShowsDemoUsersSubscription(t *testing.T) {
	db := testDB(t)
	store := Store{DB: db}
	demoID, err := store.ensureDemoUser(demoEmail)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO subscriptions(user_id, geography, minimum_magnitude) VALUES (?, ?, ?)", demoID, "europe", 4.5); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/subscriptions", nil)
	rec := httptest.NewRecorder()
	store.listSubscriptions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "europe") || !strings.Contains(body, "M4.5") {
		t.Fatalf("demo subscription missing from response: %s", body)
	}
}
func TestCreateSubscriptionPersistsForDemoUserAndRedirects(t *testing.T) {
	db := testDB(t)
	store := Store{DB: db}
	form := url.Values{"geography": {"europe"}, "magnitude": {"4.5"}, "email": {"alerts@example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	store.createSubscription(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/subscriptions" {
		t.Fatalf("Location = %q, want /subscriptions", got)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM subscriptions s
		JOIN users u ON u.id = s.user_id
		WHERE u.email = ? AND s.geography = ? AND s.minimum_magnitude = ? AND s.recipient_email = ?`,
		demoEmail, "europe", 4.5, "alerts@example.com").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("persisted matching subscriptions = %d, want 1", count)
	}
}

func TestCreateSubscriptionRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name      string
		geography string
		magnitude string
		email     string
	}{
		{name: "non-numeric magnitude", geography: "europe", magnitude: "large", email: "alerts@example.com"},
		{name: "unsupported geography", geography: "moon", magnitude: "4.5", email: "alerts@example.com"},
		{name: "unsupported magnitude", geography: "europe", magnitude: "5", email: "alerts@example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := Store{DB: testDB(t)}
			form := url.Values{"geography": {tt.geography}, "magnitude": {tt.magnitude}, "email": {tt.email}}
			req := httptest.NewRequest(http.MethodPost, "/subscriptions", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()

			store.createSubscription(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			var count int
			if err := store.DB.QueryRow("SELECT count(*) FROM subscriptions").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("created %d subscriptions for invalid input, want 0", count)
			}
		})
	}
}

func TestCreateSubscriptionRejectsMalformedForm(t *testing.T) {
	store := Store{DB: testDB(t)}
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", strings.NewReader("%zz"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	store.createSubscription(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestCreateSubscriptionRequiresValidEmail(t *testing.T) {
 for _, email := range []string{"", "not-an-email"} {
  store := Store{DB:testDB(t)}
  form := url.Values{"geography":{"europe"}, "magnitude":{"4.5"}, "email":{email}}
  req := httptest.NewRequest(http.MethodPost, "/subscriptions", strings.NewReader(form.Encode()))
  req.Header.Set("Content-Type","application/x-www-form-urlencoded")
  rec := httptest.NewRecorder()
  store.createSubscription(rec,req)
  if rec.Code != http.StatusBadRequest { t.Fatalf("email %q: status=%d want 400",email,rec.Code) }
 }
}
