package validation

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
)

type testPayload struct {
	Email    string `json:"email" binding:"required,email"`
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Password string `json:"password" binding:"password_complexity"`
	Nickname string `json:"nickname" binding:"nfcmax=5"`
}

func newJSONContext(t *testing.T, body string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, rec
}

func TestBindJSONValid(t *testing.T) {
	c, _ := newJSONContext(t, `{
		"email": "user@example.com",
		"name": "AB",
		"password": "Abcdef1!",
		"nickname": "abcde"
	}`)
	var payload testPayload
	if err := BindJSON(c, &payload); err != nil {
		t.Fatalf("BindJSON: %v", err)
	}
	if payload.Email != "user@example.com" || payload.Name != "AB" {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestBindJSONValidationErrors(t *testing.T) {
	c, _ := newJSONContext(t, `{
		"email": "not-an-email",
		"name": "A",
		"password": "weak",
		"nickname": "abcdef"
	}`)
	var payload testPayload
	err := BindJSON(c, &payload)
	if err == nil {
		t.Fatal("expected a validation error")
	}
	appErr, ok := err.(*apperror.Error)
	if !ok {
		t.Fatalf("error type = %T", err)
	}
	if appErr.Status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", appErr.Status)
	}
	if len(appErr.Errors) != 4 {
		t.Fatalf("field errors = %+v", appErr.Errors)
	}
	fields := map[string]bool{}
	for _, item := range appErr.Errors {
		fields[item.Field] = true
		if item.Message == "" {
			t.Fatalf("empty message for %s", item.Field)
		}
	}
	for _, field := range []string{"email", "name", "password", "nickname"} {
		if !fields[field] {
			t.Errorf("missing field error for %s: %+v", field, appErr.Errors)
		}
	}
}

func TestBindJSONNormalizesNFC(t *testing.T) {
	c, _ := newJSONContext(t, `{"name":"e\u0301"}`)
	var payload struct {
		Name string `json:"name"`
	}
	if err := BindJSON(c, &payload); err != nil {
		t.Fatalf("BindJSON: %v", err)
	}
	if payload.Name != "é" {
		t.Fatalf("name = %q, want NFC-normalized é", payload.Name)
	}
}

func TestBindJSONTypeError(t *testing.T) {
	c, _ := newJSONContext(t, `{"name":123}`)
	var payload struct {
		Name string `json:"name"`
	}
	err := BindJSON(c, &payload)
	if err == nil {
		t.Fatal("expected a type error")
	}
	appErr, ok := err.(*apperror.Error)
	if !ok || appErr.Status != http.StatusBadRequest {
		t.Fatalf("error = %#v", err)
	}
}

func TestBindJSONMaxBytes(t *testing.T) {
	c, rec := newJSONContext(t, `{"name":"abcdef"}`)
	c.Request.Body = http.MaxBytesReader(rec, c.Request.Body, 5)

	var payload struct {
		Name string `json:"name"`
	}
	err := BindJSON(c, &payload)
	if err == nil {
		t.Fatal("expected a body-too-large error")
	}
	appErr, ok := err.(*apperror.Error)
	if !ok || appErr.Status != http.StatusRequestEntityTooLarge {
		t.Fatalf("error = %#v", err)
	}
}

func TestGetUUIDParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	if _, err := GetUUIDParam(c, "id"); err == nil {
		t.Fatal("expected an error for a missing parameter")
	}

	c.Params = gin.Params{{Key: "id", Value: "bad"}}
	if _, err := GetUUIDParam(c, "id"); err == nil {
		t.Fatal("expected an error for an invalid UUID")
	}

	want := uuid.New()
	c.Params = gin.Params{{Key: "id", Value: want.String()}}
	got, err := GetUUIDParam(c, "id")
	if err != nil || got != want {
		t.Fatalf("GetUUIDParam = %v, %v", got, err)
	}
}

func TestGetStringAndInt64Param(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = gin.Params{{Key: "name", Value: "value"}, {Key: "page", Value: "42"}}

	name, err := GetStringParam(c, "name")
	if err != nil || name != "value" {
		t.Fatalf("GetStringParam = %q, %v", name, err)
	}
	page, err := GetInt64Param(c, "page")
	if err != nil || page != 42 {
		t.Fatalf("GetInt64Param = %d, %v", page, err)
	}

	c.Params = gin.Params{{Key: "page", Value: "not-a-number"}}
	if _, err := GetInt64Param(c, "page"); err == nil {
		t.Fatal("expected an error for an invalid int64")
	}
}
