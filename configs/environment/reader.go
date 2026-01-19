package environment

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/stelmakhdigital/todo_api/configs/logger/console"
)

var AppConfigs *Configs

func NewConfigs() *Configs {
	err := godotenv.Load()
	if err != nil {
		console.Log.Warning("Не удалось найти .env файл. Используется системная конфигурация")
	}

	AppConfigs = &Configs{
		Api: ApiConf{
			Prefix:  getEnv("API_PREFIX", "todo"),
			Version: getEnv("API_VERSION", "v1"),
		},
		App: AppConf{
			Host:     getEnv("APP_HOST", "localhost"),
			Port:     getEnv("APP_PORT", 8181),
			LogLevel: getEnv("APP_LOG_LEVEL", 20),
		},
		Utils: UtilsConf{
			SkipUrls: getEnv("APP_UTILS_SKIP_URLS", "swagger, liveness-probe, readiness-probe"),
		},
	}
	return AppConfigs
}

func getEnv[T string | int](key string, defaultValue T) T {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	var result any
	switch any(defaultValue).(type) {
	case int:
		if intVal, err := strconv.Atoi(value); err == nil {
			result = intVal
		} else {
			result = defaultValue
		}
	case string:
		result = value
	}

	return result.(T)
}
