package roombook

type Operation struct {
	Method, Path, Access, Test string
	Success                    int
}
type Specification struct {
	OpenAPI    string
	Operations []Operation
	Errors     map[string]int
	Rules      map[string]string
}

func Contract() Specification {
	return Specification{OpenAPI: "3.1.0", Operations: []Operation{
		{"GET", "/api/v1/rooms", "session", "TestRoomLifecycle", 200},
		{"GET", "/api/v1/rooms/{id}", "session", "TestRoomLifecycle", 200},
		{"POST", "/api/v1/rooms", "admin", "TestRoomLifecycle", 201},
		{"PUT", "/api/v1/rooms/{id}", "admin", "TestRoomLifecycle", 200},
		{"DELETE", "/api/v1/rooms/{id}", "admin", "TestRoomLifecycle", 204},
		{"GET", "/api/v1/bookings", "owner-or-admin", "TestOwnership", 200},
		{"GET", "/api/v1/bookings/{id}", "owner-or-admin", "TestOwnership", 200},
		{"POST", "/api/v1/bookings", "session", "TestBookingRace", 201},
		{"POST", "/api/v1/bookings/{id}/cancel", "owner-only", "TestOwnership", 200},
		{"POST", "/api/v1/auth/register", "public", "TestCredentials", 201},
		{"POST", "/api/v1/auth/login", "public", "TestCredentials", 200},
		{"POST", "/api/v1/auth/refresh", "cookie-csrf", "TestRevocation", 200},
		{"POST", "/api/v1/auth/logout", "cookie-csrf", "TestRevocation", 204},
		{"GET", "/api/v1/me", "session", "TestRevocation", 200},
		{"GET", "/health/live", "technical", "TestOperations", 200},
		{"GET", "/health/ready", "technical", "TestOperations", 200},
		{"GET", "/metrics", "technical", "TestOperations", 200},
	}, Errors: map[string]int{"invalid_input": 400, "invalid_id": 400, "invalid_json": 400, "invalid_query": 400, "invalid_credentials": 400, "csrf": 403, "not_ready": 503, "unauthorized": 401, "forbidden": 403, "not_found": 404, "method": 405, "conflict": 409, "body_limit": 413, "content_type": 415, "rate_limit": 429, "internal": 500}, Rules: map[string]string{
		"roomID": "positive-int64", "money": "int64-kopecks-BYN-0..10000000", "capacity": "1..1000", "name": "TrimSpace;1..80-codepoints;ToLower;global-unique;no-NFC",
		"interval": "UTC-RFC3339;[start,end);start<end;active-only", "owner": "verified-session-only", "deletion": "history-restrict-409", "cancel": "own-repeat-200", "input": "one-object;unknown-rejected;64KiB;no-trailing-json",
		"family": "7d-absolute;one-use-refresh;reuse-revokes;logout-revokes-descendants-and-access",
	}}
}
