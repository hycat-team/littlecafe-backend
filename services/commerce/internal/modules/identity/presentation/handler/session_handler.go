package handler

import (
	"bytes"
	"context"
	"io"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// SessionUseCase is the refresh/logout slice consumed by the HTTP handler.
type SessionUseCase interface {
	Refresh(ctx context.Context, refreshToken string) (*identitydto.TokenResponse, error)
	Logout(ctx context.Context, accountID uuid.UUID, accessToken, refreshToken string) error
	LogoutAll(ctx context.Context, accountID uuid.UUID, accessToken string) error
}

// SessionHandler owns the US2 HTTP operations.
type SessionHandler struct {
	sessions SessionUseCase
	cookies  *AuthCookieWriter
}

// NewSessionHandler builds the US2 handler.
func NewSessionHandler(sessions SessionUseCase, cookies *AuthCookieWriter) *SessionHandler {
	return &SessionHandler{sessions: sessions, cookies: cookies}
}

// Refresh implements POST /identity/auth/refresh. The refresh token is read
// from the body first and falls back to the refresh_token cookie.
func (h *SessionHandler) Refresh(c *gin.Context) error {
	var body openapi.RefreshSessionJSONRequestBody
	if err := bindOptionalJSON(c, &body); err != nil {
		return err
	}

	token := ""
	if body.RefreshToken != nil {
		token = *body.RefreshToken
	}
	if token == "" {
		token = h.cookies.RefreshToken(c)
	}

	result, err := h.sessions.Refresh(c.Request.Context(), token)
	if err != nil {
		return err
	}
	h.cookies.Write(c, *result)
	presentation.Success(c, presentation.Message(c, locales.SuccessSessionRefreshed), toOpenAPITokenResponse(*result))
	return nil
}

// Logout implements POST /identity/auth/logout.
func (h *SessionHandler) Logout(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	accessToken, err := contextutils.GetAccessToken(c)
	if err != nil {
		return err
	}

	var body openapi.LogoutJSONRequestBody
	if err := bindOptionalJSON(c, &body); err != nil {
		return err
	}
	token := ""
	if body.RefreshToken != nil {
		token = *body.RefreshToken
	}
	if token == "" {
		token = h.cookies.RefreshToken(c)
	}

	if err := h.sessions.Logout(c.Request.Context(), accountID, accessToken, token); err != nil {
		return err
	}
	h.cookies.Clear(c)
	presentation.NoContent(c)
	return nil
}

// LogoutAll implements POST /identity/auth/logout-all.
func (h *SessionHandler) LogoutAll(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	accessToken, err := contextutils.GetAccessToken(c)
	if err != nil {
		return err
	}

	if err := h.sessions.LogoutAll(c.Request.Context(), accountID, accessToken); err != nil {
		return err
	}
	h.cookies.Clear(c)
	presentation.NoContent(c)
	return nil
}

// bindOptionalJSON tolerates the empty body the contract allows for refresh and
// logout; a non-empty body still goes through the shared strict binder.
func bindOptionalJSON(c *gin.Context, obj any) error {
	raw, err := c.GetRawData()
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))
	return validation.BindJSON(c, obj)
}
