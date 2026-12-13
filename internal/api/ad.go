package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/slinxlink/node/internal/database"
)

func GetAd(c *gin.Context) {
	var ad database.Ad
	database.DB.Limit(1).Find(&ad)
	c.JSON(http.StatusOK, gin.H{
		"title":    ad.Title,
		"subtitle": ad.Subtitle,
		"content":  ad.Content,
		"link":     ad.Link,
		"logo":     ad.Logo,
	})
}
