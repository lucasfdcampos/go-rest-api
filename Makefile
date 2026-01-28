.PHONY: help run build test clean install docker-up docker-down docker-logs db-status

help: ## Mostra esta ajuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Instala dependências
	go mod download
	go mod tidy

run: ## Roda aplicação local com Air (live reload)
	air

build: ## Compila a aplicação
	go build -o bin/api cmd/api/main.go

test: ## Roda testes
	go test -v ./...

clean: ## Limpa arquivos gerados
	rm -rf tmp/ bin/ build-errors.log

dev: install run ## Instala dependências e roda em modo desenvolvimento

# Docker commands
docker-up: ## Sobe containers (PostgreSQL + API)
	docker-compose up -d

docker-down: ## Para e remove containers
	docker-compose down

docker-logs: ## Mostra logs dos containers
	docker-compose logs -f

docker-restart: ## Reinicia containers
	docker-compose restart

docker-clean: ## Remove containers, volumes e imagens
	docker-compose down -v --rmi all

db-status: ## Verifica status do PostgreSQL
	docker-compose exec postgres pg_isready -U postgres

db-shell: ## Abre shell do PostgreSQL
	docker-compose exec postgres psql -U postgres -d characters_db

db-tables: ## Lista tabelas do banco
	docker-compose exec postgres psql -U postgres -d characters_db -c "\dt"

db-users: ## Lista usuários da tabela users
	docker-compose exec postgres psql -U postgres -d characters_db -c "SELECT id, username, email, full_name, is_active, created_at FROM users;"

db-characters: ## Lista personagens da tabela characters
	docker-compose exec postgres psql -U postgres -d characters_db -c "SELECT id, name, class, level, health, mana, user_id, created_at FROM characters;"
