package utils

import (
	"fmt"
	"net/http"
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

// VersionRoute позволяет версионировать эндпоинты
//
// Например: VersionRoute(mux, "GET", "/api", "/v1", "/liveness-probe", h.LivenessProbe)
func VersionRoute(mux *http.ServeMux, method, rootPath, version, urlPath string, handler http.HandlerFunc) {
	fullPath := fmt.Sprintf("%s %s%s%s", method, rootPath, version, urlPath)
	mux.HandleFunc(fullPath, handler)
}
