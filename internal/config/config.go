package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	RootDir   string
	Host      string
	Port      int
	Username  string
	Password  string
	LocalOnly bool
	ShareTTL  time.Duration
}

func Load() (Config, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return Config{}, fmt.Errorf("get working directory: %w", err)
	}

	defaultRoot := envString("SHARE_QR_ROOT", cwd)
	defaultHost := envString("SHARE_QR_HOST", "0.0.0.0")
	defaultPort := envInt("SHARE_QR_PORT", 8080)
	defaultUser := envString("SHARE_QR_USERNAME", "")
	defaultPass := envString("SHARE_QR_PASSWORD", "")
	defaultLocalOnly := envBool("SHARE_QR_LOCAL_ONLY", true)
	defaultShareTTL := envDuration("SHARE_QR_SHARE_TTL", 24*time.Hour)

	cfg := Config{}
	flag.StringVar(&cfg.RootDir, "root", defaultRoot, "directory to share")
	flag.StringVar(&cfg.Host, "host", defaultHost, "host/interface to bind")
	flag.IntVar(&cfg.Port, "port", defaultPort, "port to listen on")
	flag.StringVar(&cfg.Username, "username", defaultUser, "basic auth username")
	flag.StringVar(&cfg.Password, "password", defaultPass, "basic auth password")
	flag.BoolVar(&cfg.LocalOnly, "local-only", defaultLocalOnly, "allow only loopback/private network clients")
	flag.DurationVar(&cfg.ShareTTL, "share-ttl", defaultShareTTL, "share link expiration")
	flag.Parse()

	if cfg.Port < 1 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("invalid port: %d", cfg.Port)
	}
	if cfg.Password != "" && cfg.Username == "" {
		cfg.Username = "share"
	}

	root, err := filepath.Abs(cfg.RootDir)
	if err != nil {
		return Config{}, fmt.Errorf("resolve root directory: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return Config{}, fmt.Errorf("stat root directory: %w", err)
	}
	if !info.IsDir() {
		return Config{}, fmt.Errorf("root is not a directory: %s", root)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err == nil {
		root = resolvedRoot
	}
	cfg.RootDir = root

	return cfg, nil
}

func envString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
