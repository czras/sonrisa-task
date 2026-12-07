package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

const defaultUSGSFeedURL = "https://earthquake.usgs.gov/earthquakes/feed/v1.0/summary/all_day.geojson"

// Earthquake is the source-independent representation used by matching and persistence.
type Earthquake struct {
	SourceID  string
	Magnitude *float64
	Place     string
	EventTime time.Time
	UpdatedAt time.Time
	Longitude float64
	Latitude  float64
	DepthKM   float64
	EventURL  string
}

type USGSClient struct {
	HTTPClient *http.Client
	FeedURL    string
}

type usgsFeatureCollection struct {
	Features []struct {
		ID         string `json:"id"`
		Properties struct {
			Magnitude *float64 `json:"mag"`
			Place     string   `json:"place"`
			Time      int64    `json:"time"`
			Updated   int64    `json:"updated"`
			URL       string   `json:"url"`
		} `json:"properties"`
		Geometry struct {
			Coordinates []float64 `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}

// Fetch retrieves and normalizes one USGS GeoJSON feed snapshot.
func (c USGSClient) Fetch(ctx context.Context) ([]Earthquake, error) {
	feedURL := c.FeedURL
	if feedURL == "" {
		feedURL = defaultUSGSFeedURL
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create USGS request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch USGS feed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch USGS feed: unexpected HTTP status %s", resp.Status)
	}

	const maxFeedBytes = 10 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFeedBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read USGS feed: %w", err)
	}
	if len(body) > maxFeedBytes {
		return nil, fmt.Errorf("USGS feed exceeds %d bytes", maxFeedBytes)
	}

	var collection usgsFeatureCollection
	if err := json.Unmarshal(body, &collection); err != nil {
		return nil, fmt.Errorf("decode USGS feed: %w", err)
	}

	events := make([]Earthquake, 0, len(collection.Features))
	for i, feature := range collection.Features {
		event, err := normalizeUSGSFeature(feature)
		if err != nil {
			return nil, fmt.Errorf("normalize USGS feature %d: %w", i, err)
		}
		events = append(events, event)
	}
	return events, nil
}

func normalizeUSGSFeature(feature struct {
	ID         string `json:"id"`
	Properties struct {
		Magnitude *float64 `json:"mag"`
		Place     string   `json:"place"`
		Time      int64    `json:"time"`
		Updated   int64    `json:"updated"`
		URL       string   `json:"url"`
	} `json:"properties"`
	Geometry struct {
		Coordinates []float64 `json:"coordinates"`
	} `json:"geometry"`
}) (Earthquake, error) {
	if feature.ID == "" {
		return Earthquake{}, fmt.Errorf("missing source event ID")
	}
	if len(feature.Geometry.Coordinates) < 3 {
		return Earthquake{}, fmt.Errorf("missing longitude, latitude, or depth coordinates")
	}
	longitude, latitude, depth := feature.Geometry.Coordinates[0], feature.Geometry.Coordinates[1], feature.Geometry.Coordinates[2]
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return Earthquake{}, fmt.Errorf("invalid longitude %v", longitude)
	}
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
		return Earthquake{}, fmt.Errorf("invalid latitude %v", latitude)
	}
	if feature.Properties.Time <= 0 {
		return Earthquake{}, fmt.Errorf("missing or invalid origin time")
	}
	if math.IsNaN(depth) || math.IsInf(depth, 0) {
		return Earthquake{}, fmt.Errorf("invalid depth %v", depth)
	}
	if feature.Properties.Magnitude != nil && (math.IsNaN(*feature.Properties.Magnitude) || math.IsInf(*feature.Properties.Magnitude, 0)) {
		return Earthquake{}, fmt.Errorf("invalid magnitude")
	}

	updated := feature.Properties.Updated
	if updated <= 0 {
		updated = feature.Properties.Time
	}
	return Earthquake{
		SourceID:  feature.ID,
		Magnitude: feature.Properties.Magnitude,
		Place:     feature.Properties.Place,
		EventTime: time.UnixMilli(feature.Properties.Time).UTC(),
		UpdatedAt: time.UnixMilli(updated).UTC(),
		Longitude: longitude,
		Latitude:  latitude,
		DepthKM:   depth,
		EventURL:  feature.Properties.URL,
	}, nil
}

type IngestSummary struct {
	EventsInserted int
	EventsUpdated  int
	EventsIgnored  int
	DeliveryJobs   int
}

type matchingSubscription struct {
	ID               int64
	Geography        string
	MinimumMagnitude float64
	RecipientEmail   string
}

// IngestUSGS fetches the configured feed and passes its normalized events to persistence.
func (s Store) IngestUSGS(ctx context.Context, client USGSClient) (IngestSummary, error) {
	events, err := client.Fetch(ctx)
	if err != nil {
		return IngestSummary{}, err
	}
	return s.IngestEarthquakes(ctx, events)
}

// IngestEarthquakes persists source events and creates pending email delivery work
// for newly observed events. It never sends notifications.
func (s Store) IngestEarthquakes(ctx context.Context, events []Earthquake) (IngestSummary, error) {
	var summary IngestSummary
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return summary, fmt.Errorf("begin ingestion transaction: %w", err)
	}
	defer tx.Rollback()

	subscriptions, err := loadMatchingSubscriptions(ctx, tx)
	if err != nil {
		return summary, err
	}
	for _, event := range events {
		if err := validateEarthquake(event); err != nil {
			return summary, err
		}
		result, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO earthquake_events
			(source, source_id, magnitude, place, event_time_ms, updated_time_ms, longitude, latitude, depth_km, event_url)
			VALUES ('usgs', ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			event.SourceID, event.Magnitude, event.Place, event.EventTime.UnixMilli(), event.UpdatedAt.UnixMilli(),
			event.Longitude, event.Latitude, event.DepthKM, event.EventURL)
		if err != nil {
			return summary, fmt.Errorf("persist USGS event %q: %w", event.SourceID, err)
		}
		inserted, err := result.RowsAffected()
		if err != nil {
			return summary, err
		}
		if inserted == 0 {
			updated, err := tx.ExecContext(ctx, `UPDATE earthquake_events SET
				magnitude = ?, place = ?, updated_time_ms = ?, longitude = ?, latitude = ?, depth_km = ?, event_url = ?
				WHERE source = 'usgs' AND source_id = ? AND updated_time_ms < ?`,
				event.Magnitude, event.Place, event.UpdatedAt.UnixMilli(), event.Longitude, event.Latitude,
				event.DepthKM, event.EventURL, event.SourceID, event.UpdatedAt.UnixMilli())
			if err != nil {
				return summary, fmt.Errorf("update USGS event %q: %w", event.SourceID, err)
			}
			changed, err := updated.RowsAffected()
			if err != nil {
				return summary, err
			}
			if changed == 0 {
				summary.EventsIgnored++
			} else {
				summary.EventsUpdated++
			}
			continue // Revisions update the stored event but do not create another alert.
		}

		summary.EventsInserted++
		var eventID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM earthquake_events WHERE source = 'usgs' AND source_id = ?", event.SourceID).Scan(&eventID); err != nil {
			return summary, fmt.Errorf("load persisted USGS event %q: %w", event.SourceID, err)
		}
		for _, subscription := range subscriptions {
			if subscription.RecipientEmail == "" || !subscriptionMatchesEarthquake(subscription.Geography, subscription.MinimumMagnitude, event) {
				continue
			}
			job, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO delivery_jobs
				(subscription_id, event_id, channel, recipient, status)
				VALUES (?, ?, 'email', ?, 'pending')`, subscription.ID, eventID, subscription.RecipientEmail)
			if err != nil {
				return summary, fmt.Errorf("create email delivery work for subscription %d: %w", subscription.ID, err)
			}
			created, err := job.RowsAffected()
			if err != nil {
				return summary, err
			}
			summary.DeliveryJobs += int(created)
		}
	}

	if err := tx.Commit(); err != nil {
		return summary, fmt.Errorf("commit ingestion: %w", err)
	}
	return summary, nil
}

func validateEarthquake(event Earthquake) error {
	if event.SourceID == "" {
		return fmt.Errorf("earthquake source ID is required")
	}
	if event.EventTime.IsZero() || event.UpdatedAt.IsZero() {
		return fmt.Errorf("earthquake event and update timestamps are required")
	}
	if math.IsNaN(event.Longitude) || math.IsInf(event.Longitude, 0) || event.Longitude < -180 || event.Longitude > 180 {
		return fmt.Errorf("invalid earthquake longitude")
	}
	if math.IsNaN(event.Latitude) || math.IsInf(event.Latitude, 0) || event.Latitude < -90 || event.Latitude > 90 {
		return fmt.Errorf("invalid earthquake latitude")
	}
	if event.Magnitude != nil && (math.IsNaN(*event.Magnitude) || math.IsInf(*event.Magnitude, 0)) {
		return fmt.Errorf("invalid earthquake magnitude")
	}
	if math.IsNaN(event.DepthKM) || math.IsInf(event.DepthKM, 0) {
		return fmt.Errorf("invalid earthquake depth")
	}
	return nil
}

func loadMatchingSubscriptions(ctx context.Context, tx *sql.Tx) ([]matchingSubscription, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, geography, minimum_magnitude, recipient_email
		FROM subscriptions WHERE enabled = 1 ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("load enabled subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []matchingSubscription
	for rows.Next() {
		var subscription matchingSubscription
		if err := rows.Scan(&subscription.ID, &subscription.Geography, &subscription.MinimumMagnitude, &subscription.RecipientEmail); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, subscription)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscriptions: %w", err)
	}
	return subscriptions, nil
}

func subscriptionMatchesEarthquake(geography string, minimumMagnitude float64, event Earthquake) bool {
	if event.Magnitude == nil || *event.Magnitude < minimumMagnitude {
		return false
	}
	if geography == "worldwide" {
		return true
	}
	return continentForCoordinates(event.Longitude, event.Latitude) == geography
}

// continentForCoordinates is a deliberately coarse bounding-box classifier for the MVP.
// Boundary and island cases are approximate; unknown ocean points do not match a continent.
func continentForCoordinates(longitude, latitude float64) string {
	switch {
	case latitude <= -60:
		return "antarctica"
	case latitude >= 35 && latitude <= 72 && longitude >= -25 && longitude <= 60:
		return "europe"
	case latitude >= -35 && latitude < 35 && longitude >= -18 && longitude <= 52:
		return "africa"
	case latitude >= -10 && latitude < 82 && longitude > 60 && longitude <= 180:
		return "asia"
	case latitude >= 7 && latitude <= 84 && longitude >= -170 && longitude <= -50:
		return "north-america"
	case latitude >= -56 && latitude < 7 && longitude >= -82 && longitude <= -34:
		return "south-america"
	case latitude >= -50 && latitude < 0 && longitude >= 110 && longitude <= 180:
		return "oceania"
	case latitude >= -50 && latitude < 0 && longitude >= -180 && longitude <= -130:
		return "oceania"
	default:
		return "unknown"
	}
}
