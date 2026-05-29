package utils

import (
	"log"

	"github.com/gin-gonic/gin"
)

// Logs and returns an http gin json response in the format
// if err passed {"error":msg,"details":err.Error()}
// else {"error":msg}
// If no message then pass err.Error() in msg and nil in error
func ReturnAndLogError(c *gin.Context, code int, msg string, err error) {
	if err != nil {
		log.Print(msg, err)
		c.JSON(code, gin.H{"error": msg, "details": err.Error()})
	} else {
		log.Print(msg)
		c.JSON(code, gin.H{"error": msg})
	}
}

