package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Address, DatabaseDSN            string
	WorkerInterval, ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{Address: env("MODELEVIDENCEOPS_ADDR", ":8080"), DatabaseDSN: env("MODELEVIDENCEOPS_DB", "./data/model-evidence.db"), WorkerInterval: 2 * time.Second, ShutdownTimeout: 10 * time.Second}
	var err error
	if cfg.WorkerInterval, err = duration("MODELEVIDENCEOPS_WORKER_INTERVAL", cfg.WorkerInterval); err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(cfg.Address) == "" || strings.TrimSpace(cfg.DatabaseDSN) == "" {
		return Config{}, fmt.Errorf("address and database are required")
	}
	return cfg, nil
}
func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
func duration(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := time.ParseDuration(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s must be positive", key)
	}
	return v, nil
}
