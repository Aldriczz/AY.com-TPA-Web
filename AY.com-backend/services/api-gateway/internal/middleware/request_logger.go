package middleware

import "github.com/gin-gonic/gin"

// RequestLogger is Gin's logger without the WebSocket route. A browser can only pass its token in
// that URL, and Gin logs the query string. The WebSocket handler logs its own connections.
func RequestLogger() gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/api/v1/ws"}})
}
