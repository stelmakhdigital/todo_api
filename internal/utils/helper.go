package utils

import (
	"strings"
	"time"

	"github.com/stelmakhdigital/todo_api/configs/environment"
)

func IsSkipURLPath(path string, cfg *environment.Configs) bool {
	urlString := cfg.Utils.SkipUrls
	if urlString == "" {
		return false
	}

	skipPaths := make([]string, 0)

	for url := range strings.SplitSeq(urlString, ",") {
		trimmed := strings.TrimSpace(url)
		if trimmed != "" {
			skipPaths = append(skipPaths, trimmed)
		}
	}

	for _, prefix := range skipPaths {
		if strings.Contains(path, prefix) {
			return true
		}
	}

	return false
}

// DateTimeWithoutMonotonicClock - выводит время без Monotonic Clock (удобно для тестов и фильтрации)
//
// time.Now() с monotonic лучше использовать для интервального анализа или сравнения
func DateTimeWithoutMonotonicClock() time.Time {
	return time.Now().Round(0) // либо Truncate(0) для полного удаления Monotonic Clock
}
