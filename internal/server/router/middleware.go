package router

import (
	"fmt"
	"time"
)

// LoggerMiddleware is a sample middleware that logs request details
func LoggerMiddleware() HandlerFunc {
	return func(c IContext) {
		start := time.Now()

		// Process request
		c.Next()

		// Log after request processing
		latency := time.Since(start)
		clientIP := c.GetConnection().RemoteAddr().String()
		msgID := c.GetMsgID()

		fmt.Printf("[ZINX] | %3d | %13v | %15s | MsgID: %d\n",
			200, // Status code (mock)
			latency,
			clientIP,
			msgID,
		)
	}
}

// RecoveryMiddleware recovers from panics
func RecoveryMiddleware() HandlerFunc {
	return func(c IContext) {
		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("[ZINX] Panic recovered: %v\n", err)
				c.Abort()
			}
		}()
		c.Next()
	}
}
