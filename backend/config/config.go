package config

type Config struct {
	PostgresConfig PostgresConfig
	AlatConfig     AlatConfig
	HTTPConfig     HTTPConfig
}

type HTTPConfig struct {
	Port int64
}
type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     int64
	Database string
}

type AlatConfig struct {
}

func LoadConfig() (*Config, error) {
	return &Config{}, nil
}
