package utils

import (
	"strings"
	"time"

	"github.com/stelmakhdigital/todo_api/configs/environment"
)

func IsSkipURLPath(path string) bool {
	urlString := environment.AppConfigs.Utils.SkipUrls
	skipPaths := make([]string, 0)

	for url := range strings.SplitSeq(urlString, ",") {
		skipPaths = append(skipPaths, strings.TrimSpace(url))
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
