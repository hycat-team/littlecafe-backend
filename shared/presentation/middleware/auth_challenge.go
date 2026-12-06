package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
)

const authChallengeInvalidToken = `Bearer error="invalid_token"`

func setAuthChallenge(c *gin.Context, err error) {
	if appErr := apperror.From(err); appErr != nil && appErr.Status == http.StatusUnauthorized {
		c.Header("WWW-Authenticate", authChallengeInvalidToken)
	}
}
