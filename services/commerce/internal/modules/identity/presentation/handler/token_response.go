package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

const (
	defaultAccessCookieName  = "access_token"
	defaultRefreshCookieName = "refresh_token"
	defaultRefreshPath       = "/api/v1/identity/auth"
)

// AuthCookieWriter owns the Identity cookie policy. The BFF keeps both tokens
// server-side; the browser only receives HttpOnly cookies.
type AuthCookieWriter struct {
	accessName  string
	refreshName string
	refreshPath string
	domain      string
	secure      bool
	sameSite    http.SameSite
}

// NewAuthCookieWriter builds the cookie policy from the Identity config,
// applying the defaults the contract documents.
func NewAuthCookieWriter(cfg commerceconfig.IdentityCookie) *AuthCookieWriter {
	return &AuthCookieWriter{
		accessName:  firstNonEmpty(cfg.AccessName, defaultAccessCookieName),
		refreshName: firstNonEmpty(cfg.RefreshName, defaultRefreshCookieName),
		refreshPath: firstNonEmpty(cfg.RefreshPath, defaultRefreshPath),
		domain:      cfg.Domain,
		secure:      cfg.Secure,
		sameSite:    parseSameSite(cfg.SameSite),
	}
}

// Write sets the access and refresh cookies for a token response.
func (w *AuthCookieWriter) Write(c *gin.Context, token identitydto.TokenResponse) {
	c.SetSameSite(w.sameSite)
	c.SetCookie(w.accessName, token.AccessToken, token.AccessTokenExpiresInSeconds, "/", w.domain, w.secure, true)
	c.SetSameSite(w.sameSite)
	c.SetCookie(w.refreshName, token.RefreshToken, token.RefreshTokenExpiresInSeconds, w.refreshPath, w.domain, w.secure, true)
}

// RefreshToken returns the refresh_token cookie value, or an empty string when
// the client did not send one.
func (w *AuthCookieWriter) RefreshToken(c *gin.Context) string {
	value, err := c.Cookie(w.refreshName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

// Clear expires both auth cookies after logout.
func (w *AuthCookieWriter) Clear(c *gin.Context) {
	c.SetSameSite(w.sameSite)
	c.SetCookie(w.accessName, "", -1, "/", w.domain, w.secure, true)
	c.SetSameSite(w.sameSite)
	c.SetCookie(w.refreshName, "", -1, w.refreshPath, w.domain, w.secure, true)
}

func (h *Handler) writeToken(c *gin.Context, token identitydto.TokenResponse, messageKey string) {
	h.cookies.Write(c, token)
	presentation.Success(c, presentation.Message(c, messageKey), toOpenAPITokenResponse(token))
}

func firstNonEmpty(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return trimmed
	}
	return fallback
}

func parseSameSite(value string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}
