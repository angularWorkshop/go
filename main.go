package main

import (
	"log/slog"
	"time"
)

func LogRequest(logger *slog.Logger, requestID, route string, status int, duration time.Duration, err error) {
	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelError
	}
	logger.LogAttrs(nil, level, "request completed", slog.String("request_id", requestID), slog.String("route", route), slog.Int("status", status), slog.Int64("duration_ms", duration.Milliseconds()), slog.Bool("technical_error", err != nil))
}

func main() {}
