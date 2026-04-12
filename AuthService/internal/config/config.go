package config

import "time"

type Config struct {
	Port              string
	PostgresDSN       string
	JWTSecret         string
	JWTExpiry         string
	EmailServiceURL   string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
}

func LoadConfig() *Config {
	cfg := &Config{
		Port:        getEnv(PortEnv, "8080"),
		PostgresDSN: getEnv(PostgresDSNEnv, ""),

		JWTSecret: getEnv(JWTSecretEnv, ""),
		JWTExpiry: getEnv(JWTExpiryEnv, "15m"),

		EmailServiceURL: getEnv(EmailServiceURLEnv, "http://localhost:8081"),

		DBMaxOpenConns:    getEnvInt(DBMaxOpenConnsEnv, 25),
		DBMaxIdleConns:    getEnvInt(DBMaxIdleConnsEnv, 25),
		DBConnMaxLifetime: getEnvDuration(DBConnMaxLifetimeEnv, "5m"),
	}

	validate(cfg)
	return cfg
}
