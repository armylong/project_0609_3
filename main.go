package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/database"
	"voting-system_zzl/core/server"
	"voting-system_zzl/feature/activity"
	"voting-system_zzl/feature/audit"
	"voting-system_zzl/feature/blacklist"
	"voting-system_zzl/feature/comment"
	"voting-system_zzl/feature/export"
	"voting-system_zzl/feature/favorite"
	"voting-system_zzl/feature/follow"
	"voting-system_zzl/feature/group"
	"voting-system_zzl/feature/notification"
	"voting-system_zzl/feature/poll"
	"voting-system_zzl/feature/profile"
	"voting-system_zzl/feature/report"
	"voting-system_zzl/feature/search"
	"voting-system_zzl/feature/share"
	"voting-system_zzl/feature/stat"
	"voting-system_zzl/feature/tag"
	"voting-system_zzl/feature/template"
	"voting-system_zzl/feature/user"
	"voting-system_zzl/feature/vote"
)

func registerRoutes(engine *gin.Engine, cfg *config.Config, db *sql.DB) {
	api := engine.Group("/api/v1")

	user.RegisterRoutes(api, cfg, db)
	poll.RegisterRoutes(api, cfg, db)
	vote.RegisterRoutes(api, cfg, db)
	comment.RegisterRoutes(api, cfg, db)
	notification.RegisterRoutes(api, cfg, db)
	report.RegisterRoutes(api, cfg, db)
	audit.RegisterRoutes(api, cfg, db)
	stat.RegisterRoutes(api, cfg, db)
	search.RegisterRoutes(api, cfg, db)
	group.RegisterRoutes(api, cfg, db)
	favorite.RegisterRoutes(api, cfg, db)
	follow.RegisterRoutes(api, cfg, db)
	profile.RegisterRoutes(api, cfg, db)
	tag.RegisterRoutes(api, cfg, db)
	template.RegisterRoutes(api, cfg, db)
	share.RegisterRoutes(api, cfg, db)
	export.RegisterRoutes(api, cfg, db)
	activity.RegisterRoutes(api, cfg, db)
	blacklist.RegisterRoutes(api, cfg, db)
}

func main() {
	cfgPath := "config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("创建数据目录失败: %v", err)
	}

	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	engine := server.NewEngine(cfg)
	registerRoutes(engine, cfg, db)

	if err := server.Start(cfg, engine); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
