package utils

import (
	"fmt"
	"os"
	"strings"
)

// ConnectionURLBuilder func for building the Fiber listen address.
// Database/Redis connection URLs are intentionally not supported anymore.
func ConnectionURLBuilder(n string) (string, error) {
	switch n {
	case "fiber":
		host := strings.TrimSpace(os.Getenv("SERVER_HOST"))
		if host == "" {
			host = "0.0.0.0"
		}
		port := strings.TrimSpace(os.Getenv("SERVER_PORT"))
		if port == "" {
			port = strings.TrimPrefix(strings.TrimSpace(os.Getenv("PORT")), ":")
		}
		if port == "" {
			port = "5000"
		}
		return fmt.Sprintf("%s:%s", host, port), nil
	default:
		return "", fmt.Errorf("connection name '%v' is not supported", n)
	}
}
