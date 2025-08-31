package middleware

import "github.com/gin-gonic/gin"

const CtxMaskKey = "mask_fields"

type MaskingMiddleware gin.HandlerFunc

func NewMaskingMiddleware() MaskingMiddleware {
	return func(c *gin.Context) {
		if v := c.Query("mask"); v != "" {
			c.Set(CtxMaskKey, v)
		}
		c.Next()
	}
}