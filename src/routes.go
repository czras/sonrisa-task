package main

import "net/http"

// routes registers the application's HTTP endpoints.
func routes(store Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", store.home)
	mux.HandleFunc("GET /subscriptions", store.listSubscriptions)
	mux.HandleFunc("POST /subscriptions", store.createSubscription)
	return mux
}
