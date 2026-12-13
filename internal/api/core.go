package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/slinxlink/node/internal/core"
	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/update"
	"github.com/slinxlink/node/internal/util"
)

func GetCore(c *gin.Context) {
	var core database.Core
	database.DB.First(&core)
	c.JSON(http.StatusOK, core)
}

func UpdateCore(c *gin.Context) {
	var cfg database.Core
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if msg := core.Update(cfg); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	util.Info("[core] 核心配置已更新")
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func ResetCore(c *gin.Context) {
	core.Reset()
	util.Info("[core] 核心配置已重置")
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func GetCoreStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": core.Default.Status(),
	})
}

func StartCore(c *gin.Context) {
	if err := core.Default.Start(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func StopCore(c *gin.Context) {
	if err := core.Default.Stop(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// 经由本节点访问面板时，重启核心会掐断连接，所以先返回结果再重启
const restartDelay = time.Second

func restartCoreLater() {
	time.AfterFunc(restartDelay, func() {
		if err := core.Default.Restart(); err != nil {
			util.Error("[core] 核心重启失败: %v", err)
		}
	})
}

func RestartCore(c *gin.Context) {
	// 让浏览器丢掉旧连接，重启后的请求走新连接
	c.Header("Connection", "close")
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
	restartCoreLater()
}

func GetCoreConfig(c *gin.Context) {
	data, err := core.Default.ReadConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Data(http.StatusOK, "application/json", data)
}

func GetCoreProcess(c *gin.Context) {
	info, err := core.Default.Process()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}

func GetCoreVersions(c *gin.Context) {
	versions, err := update.Core.Versions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取版本列表失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": versions})
}

func SwitchCore(c *gin.Context) {
	if err := update.Core.Switch(c.Param("version")); err != nil {
		util.Error("[update] 核心切换失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	restart := core.Default.Status() == "running"
	if restart {
		c.Header("Connection", "close")
	}
	c.JSON(http.StatusOK, gin.H{"restart": restart})
	if restart {
		restartCoreLater()
	}
}
