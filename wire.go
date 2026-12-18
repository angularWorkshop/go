package roombook

import (
	"context"
	"database/sql"
	"errors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type App struct {
	DB          *sql.DB
	Key         []byte
	Origin      string
	Version     string
	Logger      io.Writer
	Requests    atomic.Int64
	stopping    atomic.Bool
	logMu       sync.Mutex
	workMu      sync.Mutex
	workers     sync.WaitGroup
	workContext context.Context
	cancelWork  context.CancelFunc
}

func NewApp(ctx context.Context, dsn string, key []byte, origin, version string, log io.Writer) (*App, error) {
	if len(key) < 32 || origin == "" || version == "" {
		return nil, errors.New("invalid configuration")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if err = Migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	workContext, cancelWork := context.WithCancel(context.Background())
	if db != nil {
		cancelWork()
		db.Close()
		return nil, errors.New("TODO: wire application")
	}
	return &App{DB: db, Key: append([]byte(nil), key...), Origin: origin, Version: version, Logger: log, workContext: workContext, cancelWork: cancelWork}, nil
}
func (a *App) Handler() http.Handler { return a.Track(http.HandlerFunc(a.serve)) }
func (a *App) Server(address string) *http.Server {
	return &http.Server{Addr: address, Handler: a.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
}
