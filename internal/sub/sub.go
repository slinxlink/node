package sub

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/slinxlink/node/internal/database"
	tpl "github.com/slinxlink/node/internal/sub/template"
	"github.com/slinxlink/node/internal/util"
)

// ── 订阅入口 ─────────────────────────────────────────────────────────

func Sub(token string) string {
	user, inbounds := getUser(token)
	if user == nil {
		return ""
	}

	host := getHost()
	var uris []string
	for _, inbound := range inbounds {
		uri := dispatch(*user, inbound, host)
		if uri != "" {
			uris = append(uris, uri)
		}
	}
	return strings.Join(uris, "\n")
}

func Clash(token string) (string, string) {
	user, inbounds := getUser(token)
	if user == nil {
		return "", ""
	}

	host := getHost()
	var proxies []string
	for _, inbound := range inbounds {
		proxy := dispatchClash(*user, inbound, host)
		if proxy != "" {
			proxies = append(proxies, proxy)
		}
	}

	name := util.SanitizeFileName(user.Name)
	if name == "" {
		name = "SLINX"
	}
	return withIcons(tpl.RenderClash(proxies), token), name
}

func Surge(token string) (string, string) {
	user, inbounds := getUser(token)
	if user == nil {
		return "", ""
	}

	host := getHost()
	var proxies []string
	var names []string
	for _, inbound := range inbounds {
		proxy := dispatchSurge(*user, inbound, host)
		if proxy != "" {
			proxies = append(proxies, proxy)
			names = append(names, inbound.Name)
		}
	}

	name := util.SanitizeFileName(user.Name)
	if name == "" {
		name = "SLINX"
	}
	conf := withIcons(tpl.RenderSurge(proxies, names), token)
	if conf != "" {
		// 必须是第一行:Surge 靠它每天回订阅地址更新,更新失败继续用旧配置
		conf = fmt.Sprintf("#!MANAGED-CONFIG %s interval=86400 strict=false\n", Url(token)[2]) + conf
	}
	return conf, name
}

// ── 信息查询 ─────────────────────────────────────────────────────────

type Data struct {
	User     database.User      `json:"user"`
	Inbounds []database.Inbound `json:"inbounds"`
	Uris     []string           `json:"uris"`
	Urls     []string           `json:"urls"`
	Jsons    []string           `json:"jsons"`
}

func Info(token string) *Data {
	var user database.User
	if database.DB.Where("token = ? AND enable = ?", token, true).First(&user).Error != nil {
		return nil
	}

	var ids []int
	if err := json.Unmarshal([]byte(user.Inbounds), &ids); err != nil {
		return nil
	}

	var inbounds []database.Inbound
	database.DB.Where("id IN ? AND enable = ?", ids, true).Find(&inbounds)

	host := getHost()
	var uris []string
	var jsons []string
	for _, inbound := range inbounds {
		uri := dispatch(user, inbound, host)
		if uri != "" {
			uris = append(uris, uri)
		}
		jsons = append(jsons, Json(user, inbound, "singbox"))
	}

	return &Data{
		User:     user,
		Inbounds: inbounds,
		Uris:     uris,
		Urls:     Url(token),
		Jsons:    jsons,
	}
}

func Usage(token string) string {
	user, _ := getUser(token)
	if user == nil {
		return ""
	}

	var expire int64
	if !user.ExpireAt.IsZero() {
		expire = user.ExpireAt.Unix()
	}

	return fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d", user.Upload, user.Download, user.TrafficLimit, expire)
}

func Url(token string) []string {
	var config database.Config
	database.DB.First(&config)

	host := config.Domain
	if host == "" {
		host = config.IPv4
	}

	scheme := "http"
	if config.Domain != "" {
		scheme = "https"
	}

	base := fmt.Sprintf("%s://%s:%d", scheme, host, config.SubPort)
	sub := fmt.Sprintf("%s%s/%s", base, config.SubPath, token)

	return []string{
		sub,
		sub + "/clash",
		sub + "/surge",
	}
}

func Uri(user database.User, inbound database.Inbound) string {
	host := getHost()
	return dispatch(user, inbound, host)
}

func Json(user database.User, inbound database.Inbound, format string) string {
	host := getHost()
	switch format {
	case "singbox":
		outbound := dispatchSingBox(user, inbound, host)
		if outbound == "" {
			return ""
		}
		return tpl.RenderSingBox([]string{outbound})
	default:
		return ""
	}
}

// ── 协议分发 ─────────────────────────────────────────────────────────

func dispatch(user database.User, inbound database.Inbound, host string) string {
	switch inbound.Protocol {
	case "vless":
		return vless(user.UUID, host, inbound)
	case "vmess":
		return vmess(user.UUID, host, inbound)
	case "hysteria":
		return hysteria(user.Password, host, inbound)
	case "trojan":
		return trojan(user.Password, host, inbound)
	case "tuic":
		return tuic(user.UUID, user.Password, host, inbound)
	case "anytls":
		return anytls(user.Password, host, inbound)
	default:
		return ""
	}
}

func dispatchClash(user database.User, inbound database.Inbound, host string) string {
	switch inbound.Protocol {
	case "vless":
		return vlessClash(user.UUID, host, inbound)
	case "vmess":
		return vmessClash(user.UUID, host, inbound)
	case "hysteria":
		return hysteriaClash(user.Password, host, inbound)
	case "trojan":
		return trojanClash(user.Password, host, inbound)
	case "tuic":
		return tuicClash(user.UUID, user.Password, host, inbound)
	case "anytls":
		return anytlsClash(user.Password, host, inbound)
	default:
		return ""
	}
}

func dispatchSurge(user database.User, inbound database.Inbound, host string) string {
	switch inbound.Protocol {
	case "vless":
		return vlessSurge(user.UUID, host, inbound)
	case "vmess":
		return vmessSurge(user.UUID, host, inbound)
	case "hysteria":
		return hysteriaSurge(user.Password, host, inbound)
	case "trojan":
		return trojanSurge(user.Password, host, inbound)
	case "tuic":
		return tuicSurge(user.UUID, user.Password, host, inbound)
	case "anytls":
		return anytlsSurge(user.Password, host, inbound)
	default:
		return ""
	}
}

func dispatchSingBox(user database.User, inbound database.Inbound, host string) string {
	switch inbound.Protocol {
	case "vless":
		return vlessSingBox(user.UUID, host, inbound)
	case "vmess":
		return vmessSingBox(user.UUID, host, inbound)
	case "hysteria":
		return hysteriaSingBox(user.Password, host, inbound)
	case "trojan":
		return trojanSingBox(user.Password, host, inbound)
	case "tuic":
		return tuicSingBox(user.UUID, user.Password, host, inbound)
	case "anytls":
		return anytlsSingBox(user.Password, host, inbound)
	default:
		return ""
	}
}

// ── 内部工具 ─────────────────────────────────────────────────────────

func getHost() string {
	var config database.Config
	database.DB.First(&config)
	if config.Domain != "" {
		return config.Domain
	}
	return config.IPv4
}

func getUser(token string) (*database.User, []database.Inbound) {
	var user database.User
	if database.DB.Where("token = ? AND enable = ?", token, true).First(&user).Error != nil {
		return nil, nil
	}
	var ids []int
	if err := json.Unmarshal([]byte(user.Inbounds), &ids); err != nil {
		return nil, nil
	}
	var inbounds []database.Inbound
	database.DB.Where("id IN ? AND enable = ?", ids, true).Find(&inbounds)
	return &user, inbounds
}

func withIcons(conf string, token string) string {
	base := strings.TrimSuffix(Url(token)[0], token) + "icon"
	return strings.ReplaceAll(conf, "__ICONS__", base)
}

// Surge 的 ech-config 要的是 PEM 去掉头尾后的那段 base64
func surgeECH(inbound database.Inbound) string {
	if !inbound.ECHEnabled || inbound.ECHConfig == "" {
		return ""
	}
	return ", ech-config=" + extractECHConfig(inbound.ECHConfig)
}

func extractECHConfig(pem string) string {
	lines := strings.Split(pem, "\n")
	var content []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "-----") {
			continue
		}
		content = append(content, line)
	}
	return strings.Join(content, "")
}
