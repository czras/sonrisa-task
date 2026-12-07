package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func earthquake(id string, magnitude float64, longitude, latitude float64, updated time.Time) Earthquake {
	return Earthquake{
		SourceID: id, Magnitude: &magnitude, Place: "test event",
		EventTime: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), UpdatedAt: updated,
		Longitude: longitude, Latitude: latitude, DepthKM: 8.2,
		EventURL: "https://earthquake.usgs.gov/earthquakes/eventpage/" + id,
	}
}

func TestUSGSClientFetchNormalizesGeoJSON(t *testing.T) {
	body := `{"type":"FeatureCollection","features":[{"id":"us123","properties":{"mag":4.6,"place":"10km test","time":1796637600000,"updated":1796637660000,"url":"https://example.test/event"},"geometry":{"type":"Point","coordinates":[19.0,47.0,12.5]}}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	events, err := (USGSClient{HTTPClient: server.Client(), FeedURL: server.URL}).Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	got := events[0]
	if got.SourceID != "us123" || got.Magnitude == nil || *got.Magnitude != 4.6 {
		t.Fatalf("unexpected normalized identity/magnitude: %#v", got)
	}
	if got.Longitude != 19 || got.Latitude != 47 || got.DepthKM != 12.5 {
		t.Fatalf("unexpected normalized coordinates: %#v", got)
	}
	if got.EventURL != "https://example.test/event" || got.EventTime.UnixMilli() != 1796637600000 {
		t.Fatalf("unexpected normalized source metadata: %#v", got)
	}
}

func TestUSGSClientRejectsBadStatusAndMalformedFeature(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "http error", status: http.StatusBadGateway, body: "upstream unavailable"},
		{name: "missing coordinates", status: http.StatusOK, body: `{"features":[{"id":"bad","properties":{"time":1796637600000},"geometry":{"coordinates":[]}}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			if _, err := (USGSClient{HTTPClient: server.Client(), FeedURL: server.URL}).Fetch(context.Background()); err == nil {
				t.Fatal("expected feed error")
			}
		})
	}
}

func TestContinentForCoordinates(t *testing.T) {
	tests := []struct {
		name      string
		longitude float64
		latitude  float64
		want      string
	}{
		{name: "Europe", longitude: 19, latitude: 47, want: "europe"},
		{name: "Africa", longitude: 20, latitude: 0, want: "africa"},
		{name: "Asia", longitude: 100, latitude: 30, want: "asia"},
		{name: "North America", longitude: -100, latitude: 40, want: "north-america"},
		{name: "South America", longitude: -60, latitude: -15, want: "south-america"},
		{name: "Oceania", longitude: 135, latitude: -25, want: "oceania"},
		{name: "Antarctica", longitude: 0, latitude: -75, want: "antarctica"},
		{name: "open ocean", longitude: -30, latitude: 0, want: "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := continentForCoordinates(tt.longitude, tt.latitude); got != tt.want {
				t.Fatalf("continentForCoordinates(%v, %v) = %q, want %q", tt.longitude, tt.latitude, got, tt.want)
			}
		})
	}
}

func TestIngestPersistsMatchesAndDeduplicates(t *testing.T) {
	db := testDB(t)
	store := Store{DB: db}
	userID, err := store.ensureDemoUser("subscriber@example.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, subscription := range []struct {
		geography string
		magnitude float64
		email     string
		enabled   int
	}{
		{geography: "europe", magnitude: 4.5, email: "europe@example.test", enabled: 1},
		{geography: "worldwide", magnitude: 6.0, email: "worldwide@example.test", enabled: 1},
		{geography: "africa", magnitude: 3.0, email: "africa@example.test", enabled: 1},
		{geography: "europe", magnitude: 3.0, email: "disabled@example.test", enabled: 0},
	} {
		if _, err := db.Exec(`INSERT INTO subscriptions(user_id, geography, minimum_magnitude, recipient_email, enabled)
			VALUES (?, ?, ?, ?, ?)`, userID, subscription.geography, subscription.magnitude, subscription.email, subscription.enabled); err != nil {
			t.Fatal(err)
		}
	}

	firstSeen := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	event := earthquake("us-test-1", 4.6, 19, 47, firstSeen)
	got, err := store.IngestEarthquakes(context.Background(), []Earthquake{event})
	if err != nil {
		t.Fatal(err)
	}
	if got.EventsInserted != 1 || got.DeliveryJobs != 1 || got.EventsUpdated != 0 {
		t.Fatalf("first ingestion summary = %+v", got)
	}

	// A later source revision updates the stored event but does not enqueue a second alert.
	revision := earthquake("us-test-1", 5.1, 19.1, 47.1, firstSeen.Add(time.Minute))
	got, err = store.IngestEarthquakes(context.Background(), []Earthquake{revision})
	if err != nil {
		t.Fatal(err)
	}
	if got.EventsUpdated != 1 || got.DeliveryJobs != 0 {
		t.Fatalf("revision ingestion summary = %+v", got)
	}

	// Re-reading the same revision is a no-op.
	got, err = store.IngestEarthquakes(context.Background(), []Earthquake{revision})
	if err != nil {
		t.Fatal(err)
	}
	if got.EventsIgnored != 1 || got.DeliveryJobs != 0 {
		t.Fatalf("duplicate ingestion summary = %+v", got)
	}

	var events, jobs int
	if err := db.QueryRow("SELECT count(*) FROM earthquake_events").Scan(&events); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT count(*) FROM delivery_jobs").Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if events != 1 || jobs != 1 {
		t.Fatalf("persisted events/jobs = %d/%d, want 1/1", events, jobs)
	}
	var channel, recipient, status string
	if err := db.QueryRow("SELECT channel, recipient, status FROM delivery_jobs").Scan(&channel, &recipient, &status); err != nil {
		t.Fatal(err)
	}
	if channel != "email" || recipient != "europe@example.test" || status != "pending" {
		t.Fatalf("delivery work = %q/%q/%q", channel, recipient, status)
	}
	var magnitude float64
	if err := db.QueryRow("SELECT magnitude FROM earthquake_events WHERE source_id = ?", "us-test-1").Scan(&magnitude); err != nil {
		t.Fatal(err)
	}
	if magnitude != 5.1 {
		t.Fatalf("stored revision magnitude = %v, want 5.1", magnitude)
	}
}

func TestIngestDoesNotMatchMissingMagnitudeOrInvalidEvent(t *testing.T) {
	db := testDB(t)
	store := Store{DB: db}
	userID, err := store.ensureDemoUser("subscriber@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO subscriptions(user_id, geography, minimum_magnitude, recipient_email)
		VALUES (?, 'worldwide', 3.0, 'alerts@example.test')`, userID); err != nil {
		t.Fatal(err)
	}
	missingMagnitude := earthquake("us-no-mag", 0, 0, 0, time.Now().UTC())
	missingMagnitude.Magnitude = nil
	got, err := store.IngestEarthquakes(context.Background(), []Earthquake{missingMagnitude})
	if err != nil {
		t.Fatal(err)
	}
	if got.EventsInserted != 1 || got.DeliveryJobs != 0 {
		t.Fatalf("missing magnitude ingestion summary = %+v", got)
	}
	invalid := missingMagnitude
	invalid.SourceID = ""
	if _, err := store.IngestEarthquakes(context.Background(), []Earthquake{invalid}); err == nil {
		t.Fatal("expected invalid event to be rejected")
	}
}

func TestSubscriptionMatchesEarthquake(t *testing.T) {
	magnitude := 6.5
	event := earthquake("match", magnitude, 19, 47, time.Now().UTC())
	for _, tc := range []struct {
		geography string
		minimum   float64
		want      bool
	}{
		{geography: "worldwide", minimum: 6.0, want: true},
		{geography: "europe", minimum: 6.0, want: true},
		{geography: "europe", minimum: 6.5, want: true},
		{geography: "europe", minimum: 6.6, want: false},
		{geography: "africa", minimum: 3.0, want: false},
	} {
		if got := subscriptionMatchesEarthquake(tc.geography, tc.minimum, event); got != tc.want {
			t.Errorf("match(%q, %.1f) = %v, want %v", tc.geography, tc.minimum, got, tc.want)
		}
	}
	if subscriptionMatchesEarthquake("worldwide", 3.0, Earthquake{Longitude: 19, Latitude: 47}) {
		t.Fatal("event with missing magnitude must not match")
	}
}

func TestUSGSClientRejectsOversizedFeed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", (10<<20)+1)))
	}))
	defer server.Close()
	if _, err := (USGSClient{HTTPClient: server.Client(), FeedURL: server.URL}).Fetch(context.Background()); err == nil {
		t.Fatal("expected oversized feed to fail")
	}
}
