package config

import "log"

func validate(cfg *Config) {

	if cfg.PostgresDSN == "" {
		log.Fatal("POSTGRES_DSN is required")
	}

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	if cfg.EmailServiceURL == "" {
		log.Fatal("EMAIL_SERVICE_URL is required")
	}
}
