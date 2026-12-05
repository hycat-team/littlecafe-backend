package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	identitysecurity "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security"
)

type fakeInternalProvider struct {
	state *ports.AuthState
	err   error
}

func (f fakeInternalProvider) Load(context.Context, uuid.UUID) (*ports.AuthState, error) {
	return f.state, f.err
}

func internalAuthStateRequest(t *testing.T, provider fakeInternalProvider, accountID string) (*httptest.ResponseRecorder, *gin.Context) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	request := httptest.NewRequest(http.MethodGet, "/internal/identity/auth-state/"+accountID, nil)
	c.Request = request
	c.Params = gin.Params{{Key: "accountId", Value: accountID}}
	if err := NewInternalAuthStateHandler(provider).Get(c); err != nil {
		t.Fatalf("Get: %v", err)
	}
	return recorder, c
}

func TestInternalAuthStateHandlerReturnsState(t *testing.T) {
	accountID := uuid.New()
	recorder, _ := internalAuthStateRequest(t, fakeInternalProvider{
		state: &ports.AuthState{Version: 7, Status: constants.AccountStatusActive},
	}, accountID.String())
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var body struct {
		AccountID string `json:"accountId"`
		Version   int64  `json:"version"`
		Status    string `json:"status"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.AccountID != accountID.String() || body.Version != 7 || body.Status != "ACTIVE" {
		t.Fatalf("body = %+v", body)
	}
}

func TestInternalAuthStateHandlerMapsErrors(t *testing.T) {
	cases := []struct {
		name   string
		param  string
		err    error
		status int
	}{
		{name: "bad uuid", param: "nope", status: http.StatusBadRequest},
		{name: "not found", param: uuid.NewString(), err: identitysecurity.ErrAccountNotFound, status: http.StatusNotFound},
		{name: "unavailable", param: uuid.NewString(), err: errors.New("db down"), status: http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder, _ := internalAuthStateRequest(t, fakeInternalProvider{err: tc.err}, tc.param)
			if recorder.Code != tc.status {
				t.Fatalf("status = %d, want %d", recorder.Code, tc.status)
			}
		})
	}
}
