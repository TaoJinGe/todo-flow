package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultHealthcheckPort = "8080"

// isHealthcheckRequest reports whether the binary was invoked with
// -healthcheck. Distroless images have no curl/wget, so the Dockerfile uses
// the server binary itself for HEALTHCHECK.
func isHealthcheckRequest(args []string) bool {
	for _, arg := range args {
		if arg == "-healthcheck" || arg == "--healthcheck" {
			return true
		}
	}
	return false
}

// runHealthcheck probes the local /api/health endpoint and returns a process
// exit code suitable for Docker HEALTHCHECK.
func runHealthcheck() int {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultHealthcheckPort
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%s/api/health", port))
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck failed: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck failed: status %d\n", resp.StatusCode)
		return 1
	}
	return 0
}
