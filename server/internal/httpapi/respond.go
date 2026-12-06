// Package httpapi exposes the REST API with Gin. Handlers only translate
// HTTP to service calls; persistence and business rules live elsewhere.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// maxBodyBytes is the hard request body limit from the protocol.
const maxBodyBytes = 4 << 20 // 4 MiB

type errorEnvelope struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func respondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorEnvelope{Error: errorDetail{Code: code, Message: message}})
}

func respondValidation(c *gin.Context, message string) {
	respondError(c, http.StatusBadRequest, "invalid_request", message)
}

func decodeJSON(c *gin.Context, dst any) error {
	decoder := json.NewDecoder(c.Request.Body)
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON object")
	}
	return nil
}

func respondDecodeError(c *gin.Context, err error) {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		respondError(c, http.StatusRequestEntityTooLarge, "payload_too_large", "request body exceeds 4 MiB")
		return
	}
	respondValidation(c, "request body must be a valid JSON object")
}
