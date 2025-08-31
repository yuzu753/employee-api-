package httpx

import (
	"strings"
	"github.com/gin-gonic/gin"
)

func ApplyMask(c *gin.Context, dto gin.H) gin.H {
	v, ok := c.Get("mask_fields")
	if !ok { return dto }
	mask := map[string]struct{}{}
	for _, f := range strings.Split(v.(string), ",") {
		mask[strings.TrimSpace(f)] = struct{}{}
	}
	for k := range dto {
		if _, yes := mask[k]; yes {
			dto[k] = "***masked***"
		}
	}
	return dto
}