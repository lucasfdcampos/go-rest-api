package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config contém todas as configurações da aplicação
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
}

// ServerConfig configurações do servidor HTTP
type ServerConfig struct {
	Port         string
	Mode         string // debug, release, test
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// DatabaseConfig configurações do banco de dados
type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	// Retry configuration para resiliência
	MaxRetries    int
	RetryInterval time.Duration
}

// JWTConfig configurações de autenticação JWT
type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

// Load carrega as configurações de arquivos .env e variáveis de ambiente
func Load() (*Config, error) {
	// Definir valores padrão PRIMEIRO (menor prioridade)
	setDefaults()

	// Configurar Viper
	viper.SetConfigFile(".env")
	viper.AutomaticEnv() // Lê variáveis de ambiente automaticamente

	// Tentar ler arquivo .env (não é erro se não existir)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("erro ao ler arquivo de configuração: %w", err)
		}
	}

	// Criar struct de configuração
	config := &Config{
		Server: ServerConfig{
			Port:         viper.GetString("APP_PORT"),
			Mode:         viper.GetString("GIN_MODE"),
			ReadTimeout:  viper.GetDuration("SERVER_READ_TIMEOUT"),
			WriteTimeout: viper.GetDuration("SERVER_WRITE_TIMEOUT"),
		},
		Database: DatabaseConfig{
			Host:            viper.GetString("DB_HOST"),
			Port:            viper.GetString("DB_PORT"),
			User:            viper.GetString("DB_USER"),
			Password:        viper.GetString("DB_PASSWORD"),
			Name:            viper.GetString("DB_NAME"),
			MaxOpenConns:    viper.GetInt("DB_MAX_OPEN_CONNS"),
			MaxIdleConns:    viper.GetInt("DB_MAX_IDLE_CONNS"),
			ConnMaxLifetime: viper.GetDuration("DB_CONN_MAX_LIFETIME"),
			MaxRetries:      viper.GetInt("DB_MAX_RETRIES"),
			RetryInterval:   viper.GetDuration("DB_RETRY_INTERVAL"),
		},
		JWT: JWTConfig{
			Secret:     viper.GetString("JWT_SECRET"),
			Expiration: viper.GetDuration("JWT_EXPIRATION"),
		},
	}

	// Validar configurações críticas
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("configuração inválida: %w", err)
	}

	return config, nil
}

// setDefaults define valores padrão para as configurações
func setDefaults() {
	// Server
	viper.SetDefault("APP_PORT", "8080")
	viper.SetDefault("GIN_MODE", "debug")
	viper.SetDefault("SERVER_READ_TIMEOUT", 10*time.Second)
	viper.SetDefault("SERVER_WRITE_TIMEOUT", 10*time.Second)

	// Database
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_MAX_OPEN_CONNS", 25)
	viper.SetDefault("DB_MAX_IDLE_CONNS", 5)
	viper.SetDefault("DB_CONN_MAX_LIFETIME", 5*time.Minute)
	viper.SetDefault("DB_MAX_RETRIES", 5)
	viper.SetDefault("DB_RETRY_INTERVAL", 2*time.Second)

	// JWT
	viper.SetDefault("JWT_EXPIRATION", 24*time.Hour)
}

// Validate valida se as configurações críticas estão presentes
func (c *Config) Validate() error {
	if c.Database.Host == "" {
		return fmt.Errorf("DB_HOST é obrigatório")
	}
	if c.Database.User == "" {
		return fmt.Errorf("DB_USER é obrigatório")
	}
	if c.Database.Password == "" {
		return fmt.Errorf("DB_PASSWORD é obrigatório")
	}
	if c.Database.Name == "" {
		return fmt.Errorf("DB_NAME é obrigatório")
	}
	if c.JWT.Secret == "" {
		return fmt.Errorf("JWT_SECRET é obrigatório")
	}
	return nil
}

// GetDSN retorna a string de conexão do PostgreSQL
func (c *Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
	)
}
