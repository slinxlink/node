package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/slinxlink/node/internal/cert"
	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/task"
	"github.com/slinxlink/node/internal/util"
)

// ── 证书 ─────────────────────────────────────────────────────────────────────

func GetCert(c *gin.Context) {
	var list []database.Cert
	database.DB.Find(&list)
	c.JSON(http.StatusOK, list)
}

func SaveCert(c *gin.Context) {
	var p struct {
		database.Cert
		CertContent string `json:"CertContent"`
		KeyContent  string `json:"KeyContent"`
	}
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if p.ID != 0 {
		var old database.Cert
		if err := database.DB.First(&old, p.ID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
			return
		}
		if p.Mode != old.Mode {
			c.JSON(http.StatusBadRequest, gin.H{"error": "申请方式不能修改"})
			return
		}
		p.Domain = old.Domain
	}

	if p.Mode == "manual" {
		if p.CertContent == "" || p.KeyContent == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "证书内容或密钥内容不能为空"})
			return
		}
		if err := cert.ApplyManual(&p.Cert, p.CertContent, p.KeyContent); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, p.Cert)
		return
	}
	if p.Acme == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择 ACME 账号"})
		return
	}
	if p.Mode == "dns" && p.Dns == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择 DNS 账号"})
		return
	}
	if p.ID != 0 {
		database.DB.Model(&p.Cert).Select("acme", "dns", "auto_renew").Updates(&p.Cert)
		database.DB.First(&p.Cert, p.ID)
		c.JSON(http.StatusOK, p.Cert)
		return
	}

	p.Domain = strings.TrimSpace(p.Domain)
	if !util.ValidateDomain(p.Domain) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "域名格式不正确"})
		return
	}
	if database.DB.Where("domain = ?", p.Domain).Take(&database.Cert{}).Error == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该域名的证书已存在"})
		return
	}
	if err := database.DB.Save(&p.Cert).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p.Cert)
}

func ToggleCertRenew(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var dbCert database.Cert
	if err := database.DB.First(&dbCert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
		return
	}
	if dbCert.Mode == "manual" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "手动上传的证书不支持自动续签"})
		return
	}
	dbCert.AutoRenew = !dbCert.AutoRenew
	database.DB.Model(&dbCert).Update("auto_renew", dbCert.AutoRenew)
	c.JSON(http.StatusOK, dbCert)
}

func DeleteCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var dbCert database.Cert
	if err := database.DB.First(&dbCert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
		return
	}
	if msg := certInUse(dbCert); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	if err := cert.RemoveCert(&dbCert); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func certInUse(dbCert database.Cert) string {
	var config database.Config
	database.DB.First(&config)
	if config.Domain != "" && config.Domain == dbCert.Domain {
		return "该证书正在被面板使用"
	}

	var inbounds []database.Inbound
	database.DB.Select("certs").Find(&inbounds)
	for _, ib := range inbounds {
		var ids []uint
		json.Unmarshal([]byte(ib.Certs), &ids)
		for _, id := range ids {
			if id == dbCert.ID {
				return "该证书有入站正在使用"
			}
		}
	}

	return ""
}

func GetCertContent(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var dbCert database.Cert
	if err := database.DB.First(&dbCert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书配置不存在"})
		return
	}

	content, err := cert.ReadCertContent(&dbCert)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, content)
}

func ApplyCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var dbCert database.Cert
	if err := database.DB.First(&dbCert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
		return
	}
	t := task.New(fmt.Sprintf("cert-%s", dbCert.Domain))
	go cert.ApplyCert(&dbCert, t)
	c.JSON(http.StatusOK, gin.H{"task_id": t.ID})
}

// ── ACME 账号 ─────────────────────────────────────────────────────────────────

func GetAcme(c *gin.Context) {
	var list []database.Acme
	database.DB.Find(&list)
	c.JSON(http.StatusOK, list)
}

func SaveAcme(c *gin.Context) {
	var p database.Acme
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if p.ID != 0 {
		var old database.Acme
		database.DB.First(&old, p.ID)
		if old.Email != p.Email || old.Provider != p.Provider || old.EabKid != p.EabKid || old.EabHmac != p.EabHmac {
			p.PrivateKey = ""
		}
	}
	if p.ID == 0 {
		database.DB.Create(&p)
		util.Info("[acme] 添加账号: %s", p.Email)
	} else {
		database.DB.Save(&p)
		util.Info("[acme] 更新账号: %s", p.Email)
	}
	if p.PrivateKey == "" {
		t := task.New(fmt.Sprintf("acme-%d", p.ID))
		go cert.RegisterAcme(&p, t)
		c.JSON(http.StatusOK, gin.H{"task_id": t.ID, "acme": p})
		return
	}
	c.JSON(http.StatusOK, p)
}

func DeleteAcme(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if database.DB.Where("acme = ?", id).Take(&database.Cert{}).Error == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该 ACME 账号有证书正在使用"})
		return
	}
	database.DB.Delete(&database.Acme{}, id)
	util.Info("[acme] 删除账号: %d", id)
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// ── DNS 账号 ──────────────────────────────────────────────────────────────────

func GetDnsAccount(c *gin.Context) {
	var list []database.DnsAccount
	database.DB.Find(&list)
	c.JSON(http.StatusOK, list)
}

func SaveDnsAccount(c *gin.Context) {
	var p database.DnsAccount
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Key = strings.TrimSpace(p.Key)
	p.Secret = strings.TrimSpace(p.Secret)
	if p.Name == "" || p.Key == "" || p.Secret == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整信息"})
		return
	}
	if p.ID == 0 {
		database.DB.Create(&p)
		util.Info("[dns] 添加 DNS 账号: %s", p.Name)
	} else {
		database.DB.Save(&p)
		util.Info("[dns] 更新 DNS 账号: %s", p.Name)
	}
	c.JSON(http.StatusOK, p)
}

func DeleteDnsAccount(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if database.DB.Where("dns = ?", id).Take(&database.Cert{}).Error == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该 DNS 账号有证书正在使用"})
		return
	}
	database.DB.Delete(&database.DnsAccount{}, id)
	util.Info("[dns] 删除 DNS 账号: %d", id)
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
