package environment

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func NewConfigs() *Configs {
	_ = godotenv.Load(".env")
	// при ошибке просто используем системные переменные окружения

	port := getEnvInt("APP_PORT", 8081)
	logLevel := mustAtoi(getEnv("APP_LOG_LEVEL", "20"), 20)

	return &Configs{
		Api: ApiConf{
			Prefix:  getEnv("API_PREFIX", "api"),
			Version: getEnv("API_VERSION", "v1"),
		},
		App: AppConf{
			Host:     getEnv("APP_HOST", "localhost"),
			Port:     port,
			LogLevel: logLevel,
		},
		Utils: UtilsConf{
			SkipUrls: getEnv("APP_UTILS_SKIP_URLS", "swagger, liveness-probe, readiness-probe"),
		},
	}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	if intVal, err := strconv.Atoi(value); err == nil {
		return intVal
	}
	return defaultValue
}

func mustAtoi(value string, defaultValue int) int {
	if intVal, err := strconv.Atoi(value); err == nil {
		return intVal
	}
	return defaultValue
}
