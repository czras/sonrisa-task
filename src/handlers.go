package main

import (
	"html/template"
	"net/mail"
	"strings"
	"net/http"
	"strconv"
)

const demoEmail = "demo@example.test"

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><title>Sonrisa alerts</title>
<body><main><h1>Earthquake alerts</h1>
<p>Local demo account: {{.Email}}</p>
<nav><a href="/subscriptions">Subscriptions</a></nav>
</main></body></html>`))

func (s Store) home(w http.ResponseWriter, r *http.Request) {
	_, err := s.ensureDemoUser(demoEmail)
	if err != nil { http.Error(w, "could not initialize demo user", 500); return }
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = page.Execute(w, map[string]string{"Email": demoEmail})
}

func (s Store) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	userID, err := s.ensureDemoUser(demoEmail)
	if err != nil { http.Error(w, "database error", 500); return }
	rows, err := s.DB.Query("SELECT id, geography, minimum_magnitude, enabled, recipient_email FROM subscriptions WHERE user_id = ? ORDER BY id", userID)
	if err != nil { http.Error(w, "database error", 500); return }
	defer rows.Close()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte("<h1>Your subscriptions</h1><ul>"))
	for rows.Next() {
		var id int64; var geography string; var magnitude float64; var enabled bool; var recipientEmail string
		if err := rows.Scan(&id, &geography, &magnitude, &enabled, &recipientEmail); err != nil { http.Error(w, "database error", 500); return }
		_, _ = w.Write([]byte("<li>#" + strconv.FormatInt(id,10) + " " + template.HTMLEscapeString(geography) + " M" + strconv.FormatFloat(magnitude,'f',1,64) + " enabled=" + strconv.FormatBool(enabled) + " recipient=" + template.HTMLEscapeString(recipientEmail) + "</li>"))
	}
	_, _ = w.Write([]byte(`</ul><form method="post" action="/subscriptions">
<label>Recipient email <input type="email" name="email" required></label>
<label>Geography <select name="geography"><option>worldwide</option><option>africa</option><option>asia</option><option>europe</option><option>north-america</option><option>south-america</option><option>oceania</option><option>antarctica</option></select></label>
<label>Minimum magnitude <select name="magnitude"><option>3</option><option>4.5</option><option>6</option></select></label>
<button type="submit">Add subscription</button></form><p><a href="/">Home</a></p>`))
}

func (s Store) createSubscription(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil { http.Error(w, "invalid form", 400); return }
	email := strings.TrimSpace(r.FormValue("email"))
	parsedEmail, emailErr := mail.ParseAddress(email)
	if emailErr != nil || parsedEmail.Address != email { http.Error(w, "valid recipient email is required", 400); return }
	geography := r.FormValue("geography")
	magnitude, err := strconv.ParseFloat(r.FormValue("magnitude"), 64)
	if err != nil { http.Error(w, "invalid magnitude", 400); return }
	userID, err := s.ensureDemoUser(demoEmail)
	if err != nil { http.Error(w, "database error", 500); return }
	result, err := s.DB.Exec("INSERT INTO subscriptions(user_id, geography, minimum_magnitude, recipient_email) VALUES (?, ?, ?, ?)", userID, geography, magnitude, email)
	if err != nil { http.Error(w, "invalid subscription", 400); return }
	if _, err := result.LastInsertId(); err != nil { http.Error(w, "database error", 500); return }
	http.Redirect(w, r, "/subscriptions", http.StatusSeeOther)
}
