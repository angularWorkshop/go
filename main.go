package main

import (
	"log/slog"
	"time"
)

func LogRequest(logger *slog.Logger, requestID, route string, status int, duration time.Duration, err error) {
	logger.Info("request", "error", err)
}

func main() {}
