package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"employmanagement/ems/internal/config"
	"employmanagement/ems/internal/controller"
	"employmanagement/ems/internal/manager"
	"employmanagement/ems/internal/middleware"
	"employmanagement/ems/internal/model"
	"employmanagement/ems/internal/pkg/crypto"
	"employmanagement/ems/internal/pkg/logger"
	"employmanagement/ems/internal/pkg/session"
	"employmanagement/ems/internal/view"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func main() {
	configPath := flag.String("config", "config.yaml", "config file path")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Error("load config: %v", err)
		os.Exit(1)
	}

	if !cfg.IsDebug() {
		gin.SetMode(gin.ReleaseMode)
	}

	cryptoSvc, err := crypto.NewService(cfg.Crypto.AESKey)
	if err != nil {
		logger.Error("crypto init: %v", err)
		os.Exit(1)
	}

	db, err := model.OpenDB(cfg)
	if err != nil {
		logger.Error("db open: %v", err)
		os.Exit(1)
	}
	if err := model.AutoMigrate(db); err != nil {
		logger.Error("migrate: %v", err)
		os.Exit(1)
	}
	if err := model.SeedAdmin(db, cryptoSvc); err != nil {
		logger.Error("seed admin: %v", err)
		os.Exit(1)
	}

	rdb := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr, DB: cfg.Redis.DB})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		logger.Error("redis ping: %v", err)
		os.Exit(1)
	}

	sessStore := session.NewStore(rdb, cfg.Session.TTLSeconds)

	authMgr := manager.NewAuthManager(db, sessStore, cryptoSvc)
	empMgr := manager.NewEmployeeManager(db, cryptoSvc)
	leaveMgr := manager.NewLeaveManager(db)
	payrollMgr := manager.NewPayrollManager(db, cryptoSvc, leaveMgr)
	assetMgr := manager.NewAssetManager(db)

	authCtrl := controller.NewAuthController(authMgr)
	empCtrl := controller.NewEmployeeController(empMgr, authMgr)
	leaveCtrl := controller.NewLeaveController(leaveMgr)
	payrollCtrl := controller.NewPayrollController(payrollMgr, authMgr)
	assetCtrl := controller.NewAssetController(assetMgr)

	handler := view.NewHandler(cfg, authCtrl, empCtrl, leaveCtrl, payrollCtrl, assetCtrl)

	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())

	authMW := middleware.AuthRequired(sessStore)
	adminMW := middleware.RequireAdmin()
	view.RegisterRoutes(r, cfg, handler, authMW, adminMW)

	go func() {
		logger.Info("server listening on %s (env=%s)", cfg.Server.Addr, cfg.Env)
		if err := r.Run(cfg.Server.Addr); err != nil {
			logger.Error("server run: %v", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println()
	logger.Info("shutting down")
}
