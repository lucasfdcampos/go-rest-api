# 🎮 API de Personagens - Guia Completo

API REST completa para gerenciamento de personagens RPG com autenticação JWT.

## 📚 Stack Tecnológica

- **Go 1.23**
- **Gin** - Framework HTTP
- **GORM** - ORM
- **PostgreSQL** - Banco de dados
- **JWT** - Autenticação
- **Docker Compose** - Containerização
- **Air** - Live reload

## 🏗️ Arquitetura

Clean Architecture com separação em camadas:

```
cmd/api/              # Entry point
internal/
  ├── config/         # Configurações (Viper)
  ├── database/       # Conexão + Migrations
  ├── domain/         # Entidades (User, Character)
  ├── repository/     # Acesso a dados
  ├── service/        # Regras de negócio
  ├── handler/        # Controllers REST
  ├── middleware/     # Auth middleware
  ├── routes/         # Definição de rotas
  ├── dto/            # Data Transfer Objects
  ├── logger/         # Logging estruturado
  └── health/         # Health checks
pkg/
  └── jwt/            # Utilitários JWT
```

## 🚀 Como Rodar

### Opção 1: Docker (Recomendado)

```bash
# Subir tudo (PostgreSQL + API)
make docker-up

# Ver logs
make docker-logs

# Parar
make docker-down
```

### Opção 2: Local

```bash
# Instalar dependências
make install

# Rodar (com live reload)
make run
```

## 📝 Endpoints da API

### Autenticação (públicos)

#### Registrar usuário
```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "player@example.com",
  "username": "player",
  "password": "senha123",
  "full_name": "Nome do Jogador"
}
```

#### Login
```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "login": "player@example.com",  # email ou username
  "password": "senha123"
}

Response:
{
  "token": "eyJhbGc...",
  "user": {
    "id": "uuid",
    "username": "player",
    "email": "player@example.com",
    "full_name": "Nome do Jogador"
  }
}
```

### Personagens

#### Listar todos (público)
```bash
GET /api/v1/characters?limit=10&offset=0
```

#### Buscar por ID (público)
```bash
GET /api/v1/characters/{id}
```

#### Meus personagens (autenticado)
```bash
GET /api/v1/characters/my
Authorization: Bearer {token}
```

#### Criar personagem (autenticado)
```bash
POST /api/v1/characters
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "Aragorn",
  "class": "warrior",  # warrior, mage, ranger, rogue, cleric
  "description": "Um guerreiro valente",
  "strength": 20,
  "intelligence": 8,
  "agility": 15
}
```

#### Atualizar personagem (autenticado)
```bash
PUT /api/v1/characters/{id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "Aragorn II",
  "strength": 25
}
```

#### Deletar personagem (autenticado)
```bash
DELETE /api/v1/characters/{id}
Authorization: Bearer {token}
```

### Health Checks

```bash
GET /health           # Status completo
GET /health/liveness  # Kubernetes liveness probe
GET /health/readiness # Kubernetes readiness probe
```

## 🎮 Regras de Negócio

### Classes de Personagens

Cada classe tem cálculo diferente de Health e Mana:

- **Warrior**: Health = 100 + (Strength × 5), Mana = 50
- **Mage**: Health = 100, Mana = 50 + (Intelligence × 5)
- **Ranger**: Health = 100 + (Agility × 3), Mana = 50 + (Intelligence × 2)
- **Rogue**: Health = 100 + (Agility × 4), Mana = 50
- **Cleric**: Health = 100 + (Strength × 2), Mana = 50 + (Intelligence × 4)

### Limites

- Máximo de 3 personagens por usuário
- Atributos entre 1-100
- Level entre 1-100

### Segurança

- Senhas hasheadas com bcrypt
- JWT expira em 24h
- Usuário só pode editar/deletar seus próprios personagens

## 🧪 Exemplos de Uso

### 1. Criar conta e fazer login

```bash
# Registrar
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "aragorn@example.com",
    "username": "aragorn",
    "password": "senha123",
    "full_name": "Aragorn"
  }'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "login": "aragorn",
    "password": "senha123"
  }'

# Copie o token da resposta
```

### 2. Criar personagem

```bash
TOKEN="seu_token_aqui"

curl -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Strider",
    "class": "ranger",
    "description": "Monteiro do Norte",
    "strength": 18,
    "intelligence": 12,
    "agility": 20
  }'
```

### 3. Ver seus personagens

```bash
curl http://localhost:8080/api/v1/characters/my \
  -H "Authorization: Bearer $TOKEN"
```

## 🔧 Variáveis de Ambiente

Configuráveis em `.env`:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=characters_db

# Application
APP_PORT=8080
GIN_MODE=debug  # debug, release

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRATION=24h

# Connection Pool
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5m

# Retry (resiliência)
DB_MAX_RETRIES=5
DB_RETRY_INTERVAL=2s
```

## 🛠️ Comandos Úteis

```bash
# Ver ajuda
make help

# Desenvolvimento
make dev              # Instala deps e roda
make run              # Roda com Air

# Docker
make docker-up        # Sobe containers
make docker-down      # Para containers
make docker-logs      # Ver logs
make docker-rebuild   # Rebuilda tudo

# Database
make db-status        # Status do PostgreSQL
make db-shell         # Abre psql
make db-tables        # Lista tabelas
make db-users         # Lista usuários
make db-characters    # Lista personagens

# Build
make build            # Compila binário
make test             # Roda testes
make clean            # Limpa arquivos gerados
```

## 🎯 Features Implementadas

✅ Autenticação JWT completa  
✅ CRUD de personagens  
✅ Regras de negócio por classe  
✅ Soft delete (dados não são perdidos)  
✅ Paginação  
✅ Validações robustas  
✅ Health checks  
✅ Graceful shutdown  
✅ Connection pooling  
✅ Retry automático (resiliência)  
✅ Logging estruturado  
✅ Concorrência (goroutines)  
✅ Clean Architecture  
✅ Docker Compose

## 📊 Banco de Dados

### Schema

**users**
- id (UUID, PK)
- email (unique)
- username (unique)
- password (hashed)
- full_name
- is_active
- created_at, updated_at, deleted_at

**characters**
- id (UUID, PK)
- user_id (FK → users)
- name
- class (enum)
- level, health, mana
- strength, intelligence, agility
- description
- is_active
- created_at, updated_at, deleted_at

## 🚨 Troubleshooting

**Erro: "port already in use"**
```bash
make docker-down
# ou
lsof -ti:8080 | xargs kill -9
```

**Erro: "connection refused"**
```bash
make db-status  # Verificar se PostgreSQL está rodando
```

**Rebuild completo**
```bash
make docker-clean
make docker-rebuild
```

## 📖 Próximos Passos

- [ ] Testes unitários e de integração
- [ ] Swagger/OpenAPI docs
- [ ] Rate limiting
- [ ] CORS configurável
- [ ] Refresh tokens
- [ ] Upload de avatar de personagens
- [ ] WebSockets para notificações
- [ ] Métricas (Prometheus)
- [ ] CI/CD

## 📄 Licença

MIT
- **Container**: Docker Compose
- **Arquitetura**: Clean Architecture

## 🚀 Como Rodar

### Opção 1: Com Docker (Recomendado)

Mais simples - tudo já configurado!

```bash
# Subir PostgreSQL + API
make docker-up

# Ver logs
make docker-logs

# Verificar saúde do banco
make db-status

# Parar tudo
make docker-down
```

### Opção 2: Local (Desenvolvimento)

Requer Go 1.21+ e PostgreSQL instalado localmente.

```bash
# 1. Instalar Air
go install github.com/cosmtrek/air@latest

# 2. Instalar dependências
make install

# 3. Configurar .env (ajustar DB_HOST se necessário)
cp .env.example .env

# 4. Garantir que PostgreSQL está rodando
# Depois rodar:
make run
```

### 🧪 Testando

Acesse: `http://localhost:8080`

```bash
# Health check
curl http://localhost:8080/health

# Welcome message
curl http://localhost:8080/
```

### 🐘 Acessando o PostgreSQL

```bash
# Via Docker
make db-shell

# Ou direto
docker-compose exec postgres psql -U postgres -d characters_db
```

## 📁 Estrutura do Projeto

```
go-rest-api/
├── cmd/
│   └── api/
│       └── main.go          # Entry point da aplicação
├── .air.toml                # Configuração do Air
├── docker-compose.yml       # Orquestração de containers
├── Dockerfile               # Build da aplicação
├── .env                     # Variáveis de ambiente
├── Makefile                 # Comandos úteis
├── go.mod                   # Dependências
└── README.md
```

## 🎯 Progresso

- [x] ~~Etapa 1: Setup inicial + Gin + Air~~
- [x] ~~Etapa 2: Docker Compose com PostgreSQL~~
- [x] Etapa 3: Configuração com Viper + Health Check avançado
- [x] Etapa 4: Database layer com GORM + resiliência
- [x] Etapa 5: Domain entities
- [x] Etapa 6: Repository pattern
- [x] Etapa 7: Service layer com JWT
- [x] Etapa 8: Handlers e middleware + concorrência
