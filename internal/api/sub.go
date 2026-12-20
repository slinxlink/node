package api

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/sub"
)

func GetSubscription(c *gin.Context, fs embed.FS) {
	token := c.Param("token")
	result := sub.Sub(token)
	if result == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "无效的订阅链接"})
		return
	}

	accept := c.GetHeader("Accept")
	if strings.Contains(strings.ToLower(accept), "text/html") {
		data, err := fs.ReadFile("web/dist/sub.html")
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}

		info := sub.Info(token)
		pageJSON, _ := json.Marshal(info)
		html := strings.Replace(
			string(data),
			"</head>",
			fmt.Sprintf(`<script>window.__SUB_DATA__=%s</script></head>`, pageJSON),
			1,
		)
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
		return
	}

	c.Header("Subscription-Userinfo", sub.Usage(token))
	c.Header("Profile-Update-Interval", "24")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(result))
}

func GetSubscriptionIcon(c *gin.Context) {
	data, err := sub.Icons.ReadFile("icon/" + c.Param("name"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "public, max-age=604800")
	c.Data(http.StatusOK, "image/png", data)
}

func GetClashSubscription(c *gin.Context) {
	token := c.Param("token")
	result, name := sub.Clash(token)
	if result == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "无效的订阅链接"})
		return
	}
	c.Header("Content-Disposition",
		fmt.Sprintf("attachment; filename*=UTF-8''%s", url.QueryEscape(name)))
	c.Header("Subscription-Userinfo", sub.Usage(token))
	c.Data(http.StatusOK, "text/yaml; charset=utf-8", []byte(result))
}

func GetSurgeSubscription(c *gin.Context) {
	token := c.Param("token")
	result, name := sub.Surge(token)
	if result == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "无效的订阅链接"})
		return
	}
	c.Header("Content-Disposition",
		fmt.Sprintf("attachment; filename*=UTF-8''%s.conf", url.QueryEscape(name)))
	c.Header("Subscription-Userinfo", sub.Usage(token))
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(result))
}

func GetSubscriptionUri(c *gin.Context) {
	var req struct {
		User    database.User    `json:"user"`
		Inbound database.Inbound `json:"inbound"`
	}
	c.ShouldBindJSON(&req)
	result := sub.Uri(req.User, req.Inbound)
	c.JSON(http.StatusOK, gin.H{"uri": result})
}

func GetSubscriptionUrl(c *gin.Context) {
	var req struct {
		Token string `json:"token"`
	}
	c.ShouldBindJSON(&req)
	urls := sub.Url(req.Token)
	c.JSON(http.StatusOK, gin.H{"urls": urls})
}

func GetSubscriptionJson(c *gin.Context) {
	var req struct {
		User    database.User    `json:"user"`
		Inbound database.Inbound `json:"inbound"`
		Format  string           `json:"format"` // singbox / xray
	}
	c.ShouldBindJSON(&req)
	result := sub.Json(req.User, req.Inbound, req.Format)
	c.JSON(http.StatusOK, gin.H{"json": result})
}
