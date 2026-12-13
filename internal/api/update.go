package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/slinxlink/node/internal/app"
	"github.com/slinxlink/node/internal/update"
)

func GetVersion(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"version": app.Version})
}

func CheckUpdate(c *gin.Context) {
	result, err := update.Panel.Check(app.Version)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func Update(c *gin.Context) {
	restart, err := update.Panel.Update(app.Version)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if restart {
		c.Header("Connection", "close")
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
	if restart {
		time.AfterFunc(restartDelay, update.Panel.Restart)
	}
}
