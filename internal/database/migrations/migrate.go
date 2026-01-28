package migrations

import (
	"fmt"

	"github.com/lucas/go-rest-api/internal/domain"
	"github.com/lucas/go-rest-api/internal/logger"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// RunMigrations executa todas as migrations do banco de dados
func RunMigrations(db *gorm.DB) error {
	logger.Info("🔄 Executando migrations...", nil)

	// Habilitar extensão UUID no PostgreSQL
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		return fmt.Errorf("erro ao habilitar extensão uuid-ossp: %w", err)
	}

	// AutoMigrate cria/atualiza tabelas baseado nas structs
	if err := db.AutoMigrate(
		&domain.User{},
		&domain.Character{},
	); err != nil {
		return fmt.Errorf("erro ao executar migrations: %w", err)
	}

	logger.Info("✅ Migrations executadas com sucesso", nil)
	return nil
}

// Seed popula o banco com dados iniciais (apenas para desenvolvimento)
func Seed(db *gorm.DB) error {
	logger.Info("🌱 Verificando se precisa popular dados iniciais...", nil)

	// Verificar se já existe usuário
	var count int64
	db.Model(&domain.User{}).Count(&count)
	if count > 0 {
		logger.Info("ℹ️  Dados já existem, pulando seed", nil)
		return nil
	}

	logger.Info("📝 Populando dados iniciais...", nil)

	// Criar usuários de exemplo (senha será hasheada na implementação real)
	users := []domain.User{
		{
			Email:    "admin@example.com",
			Username: "admin",
			Password: "temp123", // TODO: hashear com bcrypt
			FullName: "Administrador",
			IsActive: true,
		},
		{
			Email:    "player@example.com",
			Username: "player1",
			Password: "temp123",
			FullName: "Jogador Um",
			IsActive: true,
		},
	}

	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			return fmt.Errorf("erro ao criar usuário: %w", err)
		}
	}

	// Criar personagens de exemplo
	characters := []domain.Character{
		{
			UserID:       users[1].ID,
			Name:         "Aragorn",
			Class:        domain.ClassWarrior,
			Level:        10,
			Health:       150,
			Mana:         30,
			Strength:     20,
			Intelligence: 8,
			Agility:      15,
			Description:  "Um guerreiro valente",
		},
		{
			UserID:       users[1].ID,
			Name:         "Gandalf",
			Class:        domain.ClassMage,
			Level:        15,
			Health:       80,
			Mana:         200,
			Strength:     6,
			Intelligence: 25,
			Agility:      10,
			Description:  "Um poderoso mago",
		},
	}

	for i := range characters {
		if err := db.Create(&characters[i]).Error; err != nil {
			return fmt.Errorf("erro ao criar personagem: %w", err)
		}
	}

	logger.Info("✅ Dados iniciais criados com sucesso", logrus.Fields{
		"users":      len(users),
		"characters": len(characters),
	})

	return nil
}
