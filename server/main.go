package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"jigong/internal/api"
	"jigong/internal/db"
)

// Version 由编译时 -ldflags 注入
var Version = "dev"

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	var (
		port    = flag.String("port", env("JIGONG_PORT", "8910"), "监听端口")
		dataDir = flag.String("data-dir", env("JIGONG_DATA_DIR", "./data"), "数据目录")
		webDir  = flag.String("web-dir", env("JIGONG_WEB_DIR", "../web/dist"), "前端资源目录")
	)
	flag.Parse()

	adminUser := env("JIGONG_ADMIN_USER", "admin")
	adminPass := env("JIGONG_ADMIN_PASSWORD", "admin123")

	database, err := db.Open(*dataDir)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.Close()

	api.Version = Version
	if err := api.SeedPieceSpecs(database); err != nil {
		log.Printf("[init] 材料规格补全失败: %v", err)
	}
	if err := api.SeedCalcRules(database); err != nil {
		log.Printf("[init] 算料规则种子失败: %v", err)
	}
	srv := api.NewServer(database, *webDir, *dataDir)
	if err := srv.EnsureAdmin(adminUser, adminPass); err != nil {
		log.Fatalf("初始化管理员失败: %v", err)
	}

	// 在线更新完成后：用新二进制原地替换进程
	api.RestartHook = func() {
		if runtime.GOOS == "windows" {
			log.Println("[update] Windows 下请手动重启程序")
			return
		}
		exe := filepath.Join(*dataDir, "runtime", "jigong")
		web := filepath.Join(*dataDir, "runtime", "web")
		args := []string{exe, "-port", *port, "-data-dir", *dataDir, "-web-dir", web}
		log.Printf("[update] 重启到新版本: %s", exe)
		if err := syscall.Exec(exe, args, os.Environ()); err != nil {
			log.Printf("[update] 重启失败: %v", err)
		}
	}

	httpServer := &http.Server{
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// IPv4 一定监听；IPv6 默认关闭（审核要求：不能默认暴露公网 IPv6），
	// 可在「设置 → 网络访问」里主动开启。
	ln4, err := net.Listen("tcp4", "0.0.0.0:"+*port)
	if err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
	go func() {
		log.Printf("记工 v%s 服务已启动: http://0.0.0.0:%s  (数据目录: %s, 前端目录: %s)", Version, *port, *dataDir, *webDir)
		if err := httpServer.Serve(ln4); err != nil && err != http.ErrServerClosed {
			log.Printf("服务停止: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("关闭异常: %v", err)
	}
	log.Println("服务已停止")
}
