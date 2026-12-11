// Package handler translates HTTP requests into service calls.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"event-ticket-system/internal/model"
)

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func fail(c *gin.Context, status int, code, message string, fields map[string]string) {
	c.AbortWithStatusJSON(status, gin.H{"error": errorBody{code, message, fields}})
}

// writeError maps errors to status codes. Internal details are only logged.
func writeError(c *gin.Context, err error) {
	var appErr *model.Error
	if errors.As(err, &appErr) {
		status := map[model.Kind]int{
			model.KindValidation:       http.StatusBadRequest,
			model.KindNotFound:         http.StatusNotFound,
			model.KindConflict:         http.StatusConflict,
			model.KindInvalidReference: http.StatusUnprocessableEntity,
		}[appErr.Kind]
		fail(c, status, appErr.Code, appErr.Message, appErr.Fields)
		return
	}
	slog.Error("request failed", "error", err, "request_id", c.GetString("request_id"))
	fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong", nil)
}

func ok(c *gin.Context, status int, data any) { c.JSON(status, gin.H{"data": data}) }

func list(c *gin.Context, data any, p model.Page, total int) {
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"pagination": gin.H{
			"page": p.Number, "limit": p.Size, "total": total,
			"total_pages": (total + p.Size - 1) / p.Size,
		},
	})
}

// decode reads exactly one JSON object and explains what is wrong with bad input.
func decode(c *gin.Context, dst any) bool {
	if !strings.HasPrefix(c.GetHeader("Content-Type"), "application/json") {
		fail(c, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json", nil)
		return false
	}
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err == nil {
		if dec.Decode(&struct{}{}) != io.EOF {
			fail(c, http.StatusBadRequest, "INVALID_JSON", "request body must contain a single JSON object", nil)
			return false
		}
		return validateBinding(c, dst)
	}
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var sizeErr *http.MaxBytesError
	switch {
	case errors.Is(err, io.EOF):
		fail(c, http.StatusBadRequest, "EMPTY_BODY", "request body is empty", nil)
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		fail(c, http.StatusBadRequest, "INVALID_JSON", "request body is not valid JSON", nil)
	case errors.As(err, &typeErr):
		fail(c, http.StatusBadRequest, "INVALID_TYPE", "incorrect data type",
			map[string]string{typeErr.Field: fmt.Sprintf("expected %s", typeErr.Type)})
	case errors.As(err, &sizeErr):
		fail(c, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "request body is too large", nil)
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		fail(c, http.StatusBadRequest, "UNKNOWN_FIELD", strings.TrimPrefix(err.Error(), "json: "), nil)
	default:
		fail(c, http.StatusBadRequest, "INVALID_JSON", "request body could not be read", nil)
	}
	return false
}

// validateBinding checks the `binding` tags on the input struct.
func validateBinding(c *gin.Context, dst any) bool {
	err := binding.Validator.ValidateStruct(dst)
	if err == nil {
		return true
	}
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		writeError(c, err)
		return false
	}
	fields := map[string]string{}
	for _, fe := range invalid {
		field, _ := reflect.TypeOf(dst).Elem().FieldByName(fe.StructField())
		fields[field.Tag.Get("json")] = "is required"
	}
	writeError(c, model.Validation(fields))
	return false
}

func pathID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		fail(c, http.StatusBadRequest, "INVALID_ID", "id must be a positive integer", nil)
		return 0, false
	}
	return id, true
}

// queryInt reads an optional positive integer query parameter.
func queryInt(c *gin.Context, name string, fallback, max int) (int, bool) {
	raw := c.Query(name)
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 || n > max {
		fail(c, http.StatusBadRequest, "INVALID_QUERY", fmt.Sprintf("%s must be a number from 1 to %d", name, max), nil)
		return 0, false
	}
	return n, true
}

func pagination(c *gin.Context) (model.Page, bool) {
	number, okPage := queryInt(c, "page", 1, 1_000_000)
	if !okPage {
		return model.Page{}, false
	}
	size, okSize := queryInt(c, "limit", 10, 100)
	return model.Page{Number: number, Size: size}, okSize
}
