package config

import (
	"os"
	"strconv"
	"time"
)

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}

	val, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvDuration(key string, defaultVal string) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		v = defaultVal
	}

	d, err := time.ParseDuration(v)
	if err != nil {
		return 5 * time.Minute
	}
	return d
}
