package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func parseUintParam(c *gin.Context, key string) (uint, error) {
	raw, err := strconv.Atoi(c.Param(key))
	if err != nil {
		return 0, err
	}
	return uint(raw), nil
}
