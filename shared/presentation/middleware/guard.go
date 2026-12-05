package middleware

import "github.com/gin-gonic/gin"

// Guard is the HTTP auth middleware contract used by service routers. The
// concrete implementation consumes identity headers forwarded by the gateway;
// services never verify access tokens themselves.
type Guard interface {
	Handle() gin.HandlerFunc
	OptionalHandle() gin.HandlerFunc
}
