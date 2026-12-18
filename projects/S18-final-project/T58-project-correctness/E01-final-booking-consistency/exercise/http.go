package roombook

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}
func problem(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]any{"error": map[string]string{"code": code, "message": http.StatusText(status)}})
}
func dbProblem(w http.ResponseWriter, err error) {
	var p *pgconn.PgError
	switch {
	case errors.Is(err, ErrInput):
		problem(w, 400, "invalid_input")
	case errors.Is(err, sql.ErrNoRows):
		problem(w, 404, "not_found")
	case errors.As(err, &p):
		switch p.Code {
		case "23505", "23P01", "23503":
			problem(w, 409, "conflict")
		case "23514":
			problem(w, 400, "invalid_input")
		default:
			problem(w, 500, "internal")
		}
	default:
		problem(w, 500, "internal")
	}
}
func (a *App) serve(w http.ResponseWriter, r *http.Request) {
	a.Requests.Add(1)
	if r.URL.Path == "/health" || r.URL.Path == "/health/live" || r.URL.Path == "/health/ready" || r.URL.Path == "/metrics" {
		if r.Method != "GET" {
			problem(w, 405, "method")
			return
		}
	}
	if r.URL.Path == "/health/live" || r.URL.Path == "/health" {
		reply(w, 200, map[string]string{"version": a.Version})
		return
	}
	if r.URL.Path == "/health/ready" {
		if a.Ready(r.Context()) {
			reply(w, 200, map[string]string{"status": "ready"})
		} else {
			problem(w, 503, "not_ready")
		}
		return
	}
	if r.URL.Path == "/metrics" {
		fmt.Fprintf(w, "roombook_requests_total %d\n", a.Requests.Load())
		return
	}
	if r.URL.Path == "/api/v1/auth/register" || r.URL.Path == "/api/v1/auth/login" {
		if r.Method != "POST" {
			problem(w, 405, "method")
			return
		}
		a.credentials(w, r, strings.HasSuffix(r.URL.Path, "register"))
		return
	}
	if r.URL.Path == "/api/v1/auth/refresh" || r.URL.Path == "/api/v1/auth/logout" {
		if r.Method != "POST" {
			problem(w, 405, "method")
			return
		}
		if !a.csrf(r) {
			problem(w, 403, "csrf")
			return
		}
		c, err := r.Cookie("refresh")
		if err != nil {
			problem(w, 401, "unauthorized")
			return
		}
		logout := strings.HasSuffix(r.URL.Path, "logout")
		access, refresh, err := a.exchange(r.Context(), c.Value, logout)
		if err != nil {
			problem(w, 401, "unauthorized")
			return
		}
		cookies(w, refresh)
		if logout {
			reply(w, 204, nil)
		} else {
			reply(w, 200, map[string]string{"access": access})
		}
		return
	}
	p, err := a.authenticate(r)
	if err != nil {
		problem(w, 401, "unauthorized")
		return
	}
	if r.URL.Path == "/api/v1/me" {
		if r.Method != "GET" {
			problem(w, 405, "method")
			return
		}
		reply(w, 200, map[string]any{"id": p.ID, "role": p.Role})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 || parts[0] != "api" || parts[1] != "v1" {
		problem(w, 404, "not_found")
		return
	}
	id := int64(0)
	if len(parts) > 3 {
		id, err = strconv.ParseInt(parts[3], 10, 64)
		if err != nil || id <= 0 {
			problem(w, 400, "invalid_id")
			return
		}
	}
	switch parts[2] {
	case "rooms":
		if len(parts) > 4 {
			problem(w, 404, "not_found")
			return
		}
		a.rooms(w, r, p, id)
	case "bookings":
		if len(parts) > 5 || (len(parts) == 5 && parts[4] != "cancel") {
			problem(w, 404, "not_found")
			return
		}
		a.bookings(w, r, p, id, len(parts) == 5 && parts[4] == "cancel")
	default:
		problem(w, 404, "not_found")
	}
}
func scanRoom(row interface{ Scan(...any) error }) (Room, error) {
	var v Room
	err := row.Scan(&v.ID, &v.Name, &v.NameKey, &v.Capacity, &v.PriceCents)
	return v, err
}
func (a *App) rooms(w http.ResponseWriter, r *http.Request, p Principal, id int64) {
	if !(r.Method == "GET" || r.Method == "POST" && id == 0 || r.Method == "PUT" && id > 0 || r.Method == "DELETE" && id > 0) {
		problem(w, 405, "method")
		return
	}
	if r.Method == "GET" {
		if id > 0 {
			v, err := scanRoom(a.DB.QueryRowContext(r.Context(), `SELECT id,name,name_key,capacity,price_cents FROM rooms WHERE id=$1`, id))
			if err != nil {
				dbProblem(w, err)
			} else {
				reply(w, 200, v)
			}
			return
		}
		a.listRooms(w, r)
		return
	}
	if p.Role != "admin" {
		problem(w, 403, "forbidden")
		return
	}
	if r.Method == "DELETE" && id > 0 {
		res, err := a.DB.ExecContext(r.Context(), `DELETE FROM rooms WHERE id=$1`, id)
		if err != nil {
			dbProblem(w, err)
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			problem(w, 404, "not_found")
		} else {
			reply(w, 204, nil)
		}
		return
	}
	if (r.Method == "POST" && id == 0) || (r.Method == "PUT" && id > 0) {
		var in struct {
			Name       string `json:"name"`
			Capacity   int    `json:"capacity"`
			PriceCents *int64 `json:"priceCents"`
		}
		if !decode(w, r, &in) {
			return
		}
		if in.PriceCents == nil {
			problem(w, 400, "invalid_input")
			return
		}
		v := Room{Name: in.Name, Capacity: in.Capacity, PriceCents: *in.PriceCents}
		if v.Validate() != nil {
			problem(w, 400, "invalid_input")
			return
		}
		var err error
		status := 200
		if id == 0 {
			status = 201
			v, err = scanRoom(a.DB.QueryRowContext(r.Context(), `INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES($1,$2,$3,$4) RETURNING id,name,name_key,capacity,price_cents`, v.Name, v.NameKey, v.Capacity, v.PriceCents))
		} else {
			v, err = scanRoom(a.DB.QueryRowContext(r.Context(), `UPDATE rooms SET name=$2,name_key=$3,capacity=$4,price_cents=$5 WHERE id=$1 RETURNING id,name,name_key,capacity,price_cents`, id, v.Name, v.NameKey, v.Capacity, v.PriceCents))
		}
		if err != nil {
			dbProblem(w, err)
			return
		}
		if status == 201 {
			w.Header().Set("Location", fmt.Sprintf("/api/v1/rooms/%d", v.ID))
		}
		reply(w, status, v)
		return
	}
	problem(w, 405, "method")
}
func (a *App) listRooms(w http.ResponseWriter, r *http.Request) {
	q, parseErr := url.ParseQuery(r.URL.RawQuery)
	if parseErr != nil {
		problem(w, 400, "invalid_query")
		return
	}
	allowed := map[string]bool{"q": true, "minCapacity": true, "sort": true, "limit": true, "offset": true}
	for key, values := range q {
		if !allowed[key] || len(values) != 1 {
			problem(w, 400, "invalid_query")
			return
		}
	}
	parse := func(key string, def, min, max int) (int, bool) {
		if !q.Has(key) {
			return def, true
		}
		n, err := strconv.Atoi(q.Get(key))
		return n, err == nil && n >= min && n <= max
	}
	min, ok := parse("minCapacity", 1, 1, 1000)
	if !ok {
		problem(w, 400, "invalid_query")
		return
	}
	limit, ok := parse("limit", 20, 1, 50)
	if !ok {
		problem(w, 400, "invalid_query")
		return
	}
	offset, ok := parse("offset", 0, 0, int(^uint(0)>>1))
	if !ok {
		problem(w, 400, "invalid_query")
		return
	}
	order := `name_key COLLATE "C",id`
	if q.Get("sort") == "price" {
		order = "price_cents,id"
	} else if q.Has("sort") && q.Get("sort") != "name" {
		problem(w, 400, "invalid_query")
		return
	}
	needle := strings.ToLower(strings.TrimSpace(q.Get("q")))
	var total int
	if err := a.DB.QueryRowContext(r.Context(), `SELECT count(*) FROM rooms WHERE strpos(name_key,$1)>0 AND capacity>=$2`, needle, min).Scan(&total); err != nil {
		dbProblem(w, err)
		return
	}
	rows, err := a.DB.QueryContext(r.Context(), `SELECT id,name,name_key,capacity,price_cents FROM rooms WHERE strpos(name_key,$1)>0 AND capacity>=$2 ORDER BY `+order+` LIMIT $3 OFFSET $4`, needle, min, limit, offset)
	if err != nil {
		dbProblem(w, err)
		return
	}
	defer rows.Close()
	items := []Room{}
	for rows.Next() {
		v, err := scanRoom(rows)
		if err != nil {
			dbProblem(w, err)
			return
		}
		items = append(items, v)
	}
	if err = rows.Err(); err != nil {
		dbProblem(w, err)
		return
	}
	reply(w, 200, map[string]any{"items": items, "total": total})
}
func scanBooking(row interface{ Scan(...any) error }) (Booking, error) {
	var b Booking
	err := row.Scan(&b.ID, &b.RoomID, &b.UserID, &b.StartsAt, &b.EndsAt, &b.Status)
	b.StartsAt = b.StartsAt.UTC()
	b.EndsAt = b.EndsAt.UTC()
	return b, err
}
func (a *App) bookings(w http.ResponseWriter, r *http.Request, p Principal, id int64, cancel bool) {
	if r.Method == "POST" && cancel && id > 0 {
		b, err := a.Cancel(r.Context(), p, id)
		if err != nil {
			dbProblem(w, err)
		} else {
			reply(w, 200, b)
		}
		return
	}
	if r.Method == "POST" && id == 0 {
		var in struct {
			RoomID   int64    `json:"roomID"`
			StartsAt jsonTime `json:"startsAt"`
			EndsAt   jsonTime `json:"endsAt"`
		}
		if !decode(w, r, &in) {
			return
		}
		b, err := a.Book(r.Context(), p, Booking{RoomID: in.RoomID, StartsAt: in.StartsAt.Time, EndsAt: in.EndsAt.Time})
		if err != nil {
			dbProblem(w, err)
		} else {
			reply(w, 201, b)
		}
		return
	}
	if r.Method == "GET" && !cancel {
		if id > 0 {
			b, err := scanBooking(a.DB.QueryRowContext(r.Context(), `SELECT id,room_id,user_id,starts_at,ends_at,status FROM bookings WHERE id=$1 AND (user_id=$2 OR $3='admin')`, id, p.ID, p.Role))
			if err != nil {
				dbProblem(w, err)
			} else {
				reply(w, 200, b)
			}
			return
		}
		rows, err := a.DB.QueryContext(r.Context(), `SELECT id,room_id,user_id,starts_at,ends_at,status FROM bookings WHERE user_id=$1 OR $2='admin' ORDER BY id`, p.ID, p.Role)
		if err != nil {
			dbProblem(w, err)
			return
		}
		defer rows.Close()
		items := []Booking{}
		for rows.Next() {
			b, err := scanBooking(rows)
			if err != nil {
				dbProblem(w, err)
				return
			}
			items = append(items, b)
		}
		if err = rows.Err(); err != nil {
			dbProblem(w, err)
			return
		}
		reply(w, 200, map[string]any{"items": items})
		return
	}
	problem(w, 405, "method")
}
