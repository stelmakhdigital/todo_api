package utils

import (
	"strings"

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
