package utils

import (
	"log"

	"github.com/gin-gonic/gin"
)

func ReturnAndLogError(c *gin.Context, code int, msg string, err error) {
	if err != nil {
		log.Print(msg, err)
		c.JSON(code, gin.H{"error": msg, "details": err.Error()})
	} else {
		log.Print(msg)
		c.JSON(code, gin.H{"error": msg})
	}
}
