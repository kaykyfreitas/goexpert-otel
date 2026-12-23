package configs

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort                 string
	ServiceBURL              string
	WeatherAPIKey            string
	OTELExporterOTLPEndpoint string
	OTELServiceName          string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		HTTPPort:                 env("HTTP_PORT", ""),
		ServiceBURL:              strings.TrimRight(env("SERVICE_B_URL", "http://localhost:8081"), "/"),
		WeatherAPIKey:            os.Getenv("WEATHER_API_KEY"),
		OTELExporterOTLPEndpoint: env("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		OTELServiceName:          env("OTEL_SERVICE_NAME", ""),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
