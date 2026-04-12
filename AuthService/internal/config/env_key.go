package config

const (
	PortEnv              = "SERVER_PORT"
	PostgresDSNEnv       = "POSTGRES_DSN"
	JWTSecretEnv         = "JWT_SECRET"
	JWTExpiryEnv         = "JWT_EXPIRY"
	EmailServiceURLEnv   = "EMAIL_SERVICE_URL"
	DBMaxOpenConnsEnv    = "DB_MAX_OPEN_CONNS"
	DBMaxIdleConnsEnv    = "DB_MAX_IDLE_CONNS"
	DBConnMaxLifetimeEnv = "DB_CONN_MAX_LIFETIME"
)
