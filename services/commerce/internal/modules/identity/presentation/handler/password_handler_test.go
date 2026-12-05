package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

type fakePasswordResetUseCase struct {
	forgotFn  func(context.Context, identitydto.ForgotPasswordRequest) error
	resendFn  func(context.Context, identitydto.ResendForgotPasswordOTPRequest) error
	confirmFn func(context.Context, identitydto.ConfirmForgotPasswordOTPRequest) (*identitydto.ResetTokenResponse, error)
	resetFn   func(context.Context, identitydto.ResetPasswordRequest) error
}

func (f fakePasswordResetUseCase) ForgotPassword(ctx context.Context, req identitydto.ForgotPasswordRequest) error {
	return f.forgotFn(ctx, req)
}

func (f fakePasswordResetUseCase) ResendOTP(ctx context.Context, req identitydto.ResendForgotPasswordOTPRequest) error {
	return f.resendFn(ctx, req)
}

func (f fakePasswordResetUseCase) ConfirmOTP(ctx context.Context, req identitydto.ConfirmForgotPasswordOTPRequest) (*identitydto.ResetTokenResponse, error) {
	return f.confirmFn(ctx, req)
}

func (f fakePasswordResetUseCase) ResetPassword(ctx context.Context, req identitydto.ResetPasswordRequest) error {
	return f.resetFn(ctx, req)
}

type fakeChangePasswordUseCase struct {
	changeFn func(context.Context, uuid.UUID, identitydto.ChangePasswordRequest) error
}

func (f fakeChangePasswordUseCase) ChangePassword(ctx context.Context, accountID uuid.UUID, req identitydto.ChangePasswordRequest) error {
	return f.changeFn(ctx, accountID, req)
}

func newPasswordTestEngine(reset PasswordResetUseCase, change ChangePasswordUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(testErrorHandler)
	engine.Use(func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
		c.Set(contextutils.CtxAccessToken, "current-access")
	})
	h := NewPasswordHandler(reset, change)
	engine.POST("/forgot", presentation.WrapHandler(h.ForgotPassword))
	engine.POST("/confirm", presentation.WrapHandler(h.ConfirmForgotPasswordOtp))
	engine.POST("/resend", presentation.WrapHandler(h.ResendForgotPasswordOtp))
	engine.POST("/reset", presentation.WrapHandler(h.ResetPassword))
	engine.POST("/change", presentation.WrapHandler(h.ChangePassword))
	return engine
}

func TestPasswordHandlerForgotAndResendReturn202(t *testing.T) {
	var forgot, resend bool
	engine := newPasswordTestEngine(fakePasswordResetUseCase{
		forgotFn: func(_ context.Context, req identitydto.ForgotPasswordRequest) error {
			forgot = req.Email == "guardian@example.com"
			return nil
		},
		resendFn: func(_ context.Context, req identitydto.ResendForgotPasswordOTPRequest) error {
			resend = req.Email == "guardian@example.com"
			return nil
		},
	}, nil)

	for _, path := range []string{"/forgot", "/resend"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"email":"guardian@example.com"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("%s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}
	}
	if !forgot || !resend {
		t.Fatalf("forgot/resend calls = %v/%v", forgot, resend)
	}
}

func TestPasswordHandlerConfirmReturnsResetToken(t *testing.T) {
	engine := newPasswordTestEngine(fakePasswordResetUseCase{
		confirmFn: func(_ context.Context, req identitydto.ConfirmForgotPasswordOTPRequest) (*identitydto.ResetTokenResponse, error) {
			if req.Email != "guardian@example.com" || req.OTPCode != "123456" {
				t.Fatalf("confirm request = %+v", req)
			}
			return &identitydto.ResetTokenResponse{ResetToken: "reset-token", ExpiresInSeconds: 900}, nil
		},
	}, nil)

	req := httptest.NewRequest(http.MethodPost, "/confirm", strings.NewReader(`{"email":"guardian@example.com","otpCode":"123456"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var body struct {
		Data identitydto.ResetTokenResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data.ResetToken != "reset-token" || body.Data.ExpiresInSeconds != 900 {
		t.Fatalf("response data = %+v", body.Data)
	}
}

func TestPasswordHandlerResetAndChangeReturn200(t *testing.T) {
	var resetCalled, changeCalled bool
	engine := newPasswordTestEngine(fakePasswordResetUseCase{
		resetFn: func(_ context.Context, req identitydto.ResetPasswordRequest) error {
			resetCalled = req.ResetToken == "reset-token" && req.NewPassword == "NewPass1!" && !req.LogoutAllDevices
			return nil
		},
	}, fakeChangePasswordUseCase{
		changeFn: func(_ context.Context, accountID uuid.UUID, req identitydto.ChangePasswordRequest) error {
			changeCalled = accountID == uuid.MustParse("018f0000-0000-7000-8000-000000000001") &&
				req.CurrentPassword != nil && *req.CurrentPassword == "OldPass1!" && req.NewPassword == "NewPass1!"
			return nil
		},
	})

	resetReq := httptest.NewRequest(http.MethodPost, "/reset", strings.NewReader(`{"resetToken":"reset-token","newPassword":"NewPass1!"}`))
	resetReq.Header.Set("Content-Type", "application/json")
	resetRec := httptest.NewRecorder()
	engine.ServeHTTP(resetRec, resetReq)
	if resetRec.Code != http.StatusOK {
		t.Fatalf("reset status = %d, body = %s", resetRec.Code, resetRec.Body.String())
	}

	changeReq := httptest.NewRequest(http.MethodPost, "/change", strings.NewReader(`{"currentPassword":"OldPass1!","newPassword":"NewPass1!"}`))
	changeReq.Header.Set("Content-Type", "application/json")
	changeRec := httptest.NewRecorder()
	engine.ServeHTTP(changeRec, changeReq)
	if changeRec.Code != http.StatusOK {
		t.Fatalf("change status = %d, body = %s", changeRec.Code, changeRec.Body.String())
	}

	if !resetCalled || !changeCalled {
		t.Fatalf("reset/change calls = %v/%v", resetCalled, changeCalled)
	}
}

func TestPasswordHandlerRejectsMalformedJSON(t *testing.T) {
	engine := newPasswordTestEngine(fakePasswordResetUseCase{
		forgotFn: func(context.Context, identitydto.ForgotPasswordRequest) error { return nil },
	}, nil)

	req := httptest.NewRequest(http.MethodPost, "/forgot", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
