package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lucas/go-rest-api/internal/config"
	"github.com/lucas/go-rest-api/internal/database"
	"github.com/lucas/go-rest-api/internal/database/migrations"
	"github.com/lucas/go-rest-api/internal/handler"
	"github.com/lucas/go-rest-api/internal/logger"
	"github.com/lucas/go-rest-api/internal/repository"
	"github.com/lucas/go-rest-api/internal/routes"
	"github.com/lucas/go-rest-api/internal/service"
	"github.com/sirupsen/logrus"
)

func main() {
	// Carregar configurações
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("❌ Erro ao carregar configurações: %v\n", err)
		os.Exit(1)
	}

	// Inicializar logger
	logger.Init(cfg.Server.Mode)
	logger.Info("🚀 Iniciando aplicação...", logrus.Fields{
		"mode": cfg.Server.Mode,
		"port": cfg.Server.Port,
	})

	// Conectar ao banco de dados
	logger.Info("📦 Conectando ao banco de dados...", nil)
	db, err := database.Connect(cfg)
	if err != nil {
		logger.Error("❌ Falha ao conectar ao banco de dados", err, nil)
		os.Exit(1)
	}
	logger.Info("✅ Conexão com banco estabelecida com sucesso", nil)

	// Executar migrations
	if err := migrations.RunMigrations(db); err != nil {
		logger.Error("❌ Falha ao executar migrations", err, nil)
		os.Exit(1)
	}

	// Popular dados iniciais (apenas em desenvolvimento)
	if cfg.Server.Mode == "debug" {
		if err := migrations.Seed(db); err != nil {
			logger.Warn("⚠️  Falha ao popular dados iniciais", logrus.Fields{
				"error": err.Error(),
			})
		}
	}

	// Inicializar repositories
	repos := repository.NewRepositories(db)
	logger.Info("✅ Repositories inicializados", nil)

	// Inicializar services
	services := service.NewServices(repos, cfg)
	logger.Info("✅ Services inicializados", nil)

	// Inicializar handlers
	handlers := handler.NewHandlers(services)
	logger.Info("✅ Handlers inicializados", nil)

	// Configurar modo Gin
	gin.SetMode(cfg.Server.Mode)

	// Criar router
	router := gin.Default()

	// Configurar rotas
	routes.SetupRoutes(router, handlers, services, db)

	logger.Info("🎮 API completa configurada", logrus.Fields{
		"endpoints": []string{
			"POST /api/v1/auth/register",
			"POST /api/v1/auth/login",
			"GET  /api/v1/characters",
			"GET  /api/v1/characters/:id",
			"GET  /api/v1/characters/my (auth)",
			"POST /api/v1/characters (auth)",
			"PUT  /api/v1/characters/:id (auth)",
			"DELETE /api/v1/characters/:id (auth)",
		},
	})

	// Configurar servidor HTTP com timeouts
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Iniciar servidor em goroutine
	go func() {
		logger.Info("🌐 Servidor HTTP iniciado", logrus.Fields{
			"port": cfg.Server.Port,
			"url":  "http://localhost:" + cfg.Server.Port,
		})
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("❌ Erro ao iniciar servidor", err, nil)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("🛑 Desligando servidor...", nil)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("❌ Erro ao desligar servidor", err, nil)
	}

	// Fechar conexão com banco
	if err := database.Close(db); err != nil {
		logger.Error("❌ Erro ao fechar conexão com banco", err, nil)
	}

	logger.Info("✅ Aplicação encerrada com sucesso", nil)
}
