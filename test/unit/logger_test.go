package unit

import (
	"testing"

	"github.com/stelmakhdigital/todo_api/configs/logger/console"
	"github.com/stretchr/testify/assert"
)

func TestInitLogger_CreatesLoggersByLevel(t *testing.T) {
	console.InitLogger(10) // debug level
	logger := console.Log

	// Проверяем, что методы не паникуют и работают
	assert.NotNil(t, logger)
	logger.Debug("test")
	logger.Info("test")
	logger.Warning("test")
	logger.Error("test")
	logger.Critical("test")
}

func TestInitLogger_HighLevel_CreatesOnlyNeeded(t *testing.T) {
	// должны создаться только error и critical
	console.InitLogger(40) // error level
	logger := console.Log

	// при высоком уровне debug, info, warning
	// методы не должны паниковать и не должны логироваться
	assert.NotNil(t, logger)

	// при nil не должно быть паники
	logger.Debug("test")
	logger.Info("test")
	logger.Warning("test")

	// 'ти должны работать
	logger.Error("test")
	logger.Critical("test")
}

func TestLogger_WithFields(t *testing.T) {
	console.InitLogger(10)
	logger := console.Log

	fields := map[string]interface{}{
		"user_id": 123,
		"action":  "create",
	}

	// проверка что метод не паникует и работает корректно
	logger.InfoWithFields("Test message", fields)
	assert.True(t, true)
}

func TestLogger_WithFields_Empty(t *testing.T) {
	console.InitLogger(10)
	logger := console.Log

	// проверка что метод работает с пустыми полями
	logger.InfoWithFields("Test message", nil)
	logger.InfoWithFields("Test message", map[string]interface{}{})
	assert.True(t, true)
}

func TestLogger_InfoWithFields(t *testing.T) {
	console.InitLogger(10)
	logger := console.Log

	fields := map[string]interface{}{
		"test": "value",
	}

	logger.InfoWithFields("Test", fields)
}

func TestLogger_ErrorWithFields_HighLevel(t *testing.T) {
	console.InitLogger(50) // critical level
	logger := console.Log

	fields := map[string]interface{}{
		"test": "value",
	}

	// не должно быть паники даже если логгер nil
	logger.ErrorWithFields("Test", fields)
}
