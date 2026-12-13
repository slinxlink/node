package bootstrap

import (
	"embed"
	"fmt"
	"log"
	"time"

	"github.com/slinxlink/node/internal/api"
	"github.com/slinxlink/node/internal/cli"
	"github.com/slinxlink/node/internal/core"
	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/job"
	"github.com/slinxlink/node/internal/server"
	"github.com/slinxlink/node/internal/service"
	syncer "github.com/slinxlink/node/internal/sync"
	"github.com/slinxlink/node/internal/util"
)

func Boot(fs embed.FS) {
	// ── 0. 数据库 ────────────────────────────────────────────────────────────
	isFirstRun, err := database.Init()
	if err != nil {
		cli.Status("数据库", "初始化失败", false)
		log.Fatal(err)
	}

	if isFirstRun {
		service.BBREnable()
	}

	// ── 1. 读取配置 ──────────────────────────────────────────────────────────
	var config database.Config
	database.DB.First(&config)

	// ── 2. 初始化日志 ────────────────────────────────────────────────────────
	util.InitLog(config.LogPath, config.LogLevel, config.LogEnable)

	// ── 3. 初始化核心 ────────────────────────────────────────────────────────
	core.Default.Init()

	// ── 4. 初始化服务 ────────────────────────────────────────────────────────
	server.Init(fs)

	// ── 5. 启动Web服务 ─────────────────────────────────────────────────────
	engine := server.BuildEngine("web")
	api.RegisterRoute(engine)
	server.Web.Start(engine, config)

	// ── 6. 启动订阅服务 ─────────────────────────────────────────────────────
	engine = server.BuildEngine("sub")
	api.RegisterSubscriptionRoute(engine, config.SubPath, fs)
	server.Sub.Start(engine, config)

	// ── 7. 启动 sing-box 核心 ────────────────────────────────────────────────
	if err := core.Default.Start(); err != nil {
		cli.Status("核心", "启动失败", false)
		log.Println(err)
	} else {
		cli.Status("核心", "启动成功", true)
		database.DB.Model(&database.Core{}).Where("id = 1").Updates(map[string]interface{}{
			"version":    core.Default.Version(),
			"started_at": time.Now(),
		})
	}

	// ── 8. 启动面板对接同步 ──────────────────────────────────────────────────
	if config.BoardEnable {
		syncer.Start()
	}

	// ── 9. 启动后台任务 ──────────────────────────────────────────────────────
	job.Stats()
	job.Traffic()
	job.TrafficReset()
	job.SystemLog()
	job.CoreLogRotate()
	job.CertRenew()
	job.RulesetRefresh()
	job.AdSync()

	// ── 10. 收尾：更新启动时间、获取公网 IP ──────────────────────────────────
	database.DB.Model(&database.Config{}).Where("id = 1").Update("started_at", time.Now())

	go func() {
		ipv4, ipv6 := util.GetPublicIPs()
		bbrStatus := service.BBRStatus()
		database.DB.Model(&database.Config{}).Where("id = 1").Updates(map[string]interface{}{
			"ipv4": ipv4,
			"ipv6": ipv6,
			"bbr":  bbrStatus,
		})
		if isFirstRun {
			printFirstRun(ipv4)
		}
	}()

	cli.Status("面板", "启动成功", true)
	util.Info("[bootstrap] 面板启动")

	Shutdown()
}

func printFirstRun(ipv4 string) {
	var config database.Config
	database.DB.First(&config)

	host := ipv4
	if host == "" {
		host = "localhost"
	}
	addr := fmt.Sprintf("http://%s:%d%s", host, config.Port, config.Path)
	cli.Info("登录信息",
		[]string{"访问地址", addr},
		[]string{"用户名", config.Username},
		[]string{"密码", config.Password},
	)
}
