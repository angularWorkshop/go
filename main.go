package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/lib/pq"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Room struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Capacity   int    `json:"capacity"`
	PriceCents int64  `json:"priceCents"`
}

func handler(db *sql.DB, failReady bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, version) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if failReady || db == nil || db.PingContext(ctx) != nil {
			http.Error(w, "not ready", 503)
			return
		}
		fmt.Fprintln(w, version)
	})
	mux.HandleFunc("GET /api/v1/rooms", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if db == nil {
			http.Error(w, "storage unavailable", 500)
			return
		}
		rows, e := db.QueryContext(ctx, `SELECT id,name,capacity,price_cents FROM rooms ORDER BY name_key COLLATE "C",id`)
		if e != nil {
			http.Error(w, "storage unavailable", 500)
			return
		}
		defer rows.Close()
		items := []Room{}
		for rows.Next() {
			var v Room
			if e = rows.Scan(&v.ID, &v.Name, &v.Capacity, &v.PriceCents); e != nil {
				http.Error(w, "storage unavailable", 500)
				return
			}
			items = append(items, v)
		}
		if rows.Err() != nil {
			http.Error(w, "storage unavailable", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(struct {
			Items []Room `json:"items"`
			Total int    `json:"total"`
		}{items, len(items)})
	})
	return mux
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "identity" {
		fmt.Printf("uid=%d gid=%d\n", os.Getuid(), os.Getgid())
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "probe" {
		c := http.Client{Timeout: 2 * time.Second}
		r, e := c.Get(os.Args[2])
		if e != nil {
			os.Exit(2)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(r.Body, 65536))
		_ = json.NewEncoder(os.Stdout).Encode(struct {
			Status int
			Body   string
		}{r.StatusCode, string(b)})
		return
	}
	db, e := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal("database configuration rejected")
	}
	defer db.Close()
	db.SetMaxOpenConns(4)
	srv := &http.Server{Addr: ":8080", Handler: handler(db, os.Getenv("FAIL_READINESS") == "1"), ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	if e = srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
		log.Fatal("server failed")
	}
	stop()
	<-done
}
