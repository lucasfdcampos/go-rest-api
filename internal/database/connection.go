package database

import (
	"fmt"
	"time"

	"github.com/lucas/go-rest-api/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect estabelece conexão com o banco de dados com retry automático
func Connect(cfg *config.Config) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	dsn := cfg.GetDSN()

	// Configuração do GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	// Implementação de retry para resiliência
	for i := 0; i < cfg.Database.MaxRetries; i++ {
		db, err = gorm.Open(postgres.Open(dsn), gormConfig)
		if err == nil {
			break
		}

		if i < cfg.Database.MaxRetries-1 {
			time.Sleep(cfg.Database.RetryInterval)
			continue
		}
		return nil, fmt.Errorf("falha ao conectar ao banco após %d tentativas: %w", cfg.Database.MaxRetries, err)
	}

	// Obter pool de conexões SQL
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("erro ao obter pool de conexões: %w", err)
	}

	// Configurar pool de conexões
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)

	// Testar conexão
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("erro ao testar conexão com banco: %w", err)
	}

	return db, nil
}

// Close fecha a conexão com o banco de dados
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
