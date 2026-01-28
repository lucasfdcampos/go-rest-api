# 🔧 Exemplos de cURL - API de Personagens

Exemplos práticos de uso da API com cURL.

## 📋 Índice

- [Health Checks](#-health-checks)
- [Autenticação](#-autenticação)
- [Personagens](#-personagens)
- [Script de Teste Completo](#-script-de-teste-completo)

---

## 🏥 Health Checks

```bash
# Status completo da aplicação
curl http://localhost:8080/health

# Liveness probe (Kubernetes)
curl http://localhost:8080/health/liveness

# Readiness probe (Kubernetes)
curl http://localhost:8080/health/readiness

# Root endpoint
curl http://localhost:8080/
```

---

## 🔓 Autenticação

### Registrar Usuário (Público)

**Única rota que não requer autenticação**

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "sam@example.com",
    "username": "samwise",
    "password": "senha123",
    "full_name": "Samwise Gamgee"
  }'
```

**Resposta:**
```json
{
  "token": "eyJhbGc...",
  "user": {
    "id": "uuid",
    "username": "samwise",
    "email": "sam@example.com",
    "full_name": "Samwise Gamgee"
  }
}
```

**⚠️ Salve o token retornado:**
```bash
TOKEN="eyJhbGc..."
```

### Login (Protegido)

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "login": "samwise",
    "password": "senha123"
  }'
```

> **Nota:** Login também requer token. Use o token do registro ou de um login anterior.

---

## 🎮 Personagens

### Listar Todos os Personagens

```bash
# Lista padrão (10 por página)
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN"

# Com paginação customizada
curl "http://localhost:8080/api/v1/characters?limit=5&offset=0" \
  -H "Authorization: Bearer $TOKEN"

# Com formatação JSON (requer jq)
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" | jq
```

### Buscar Personagem por ID

```bash
# Substitua CHAR_ID pelo ID do personagem
curl http://localhost:8080/api/v1/characters/CHAR_ID \
  -H "Authorization: Bearer $TOKEN"

# Exemplo com ID real
curl http://localhost:8080/api/v1/characters/19bdae56-bb40-4fb3-ac4a-bd3d6cff5747 \
  -H "Authorization: Bearer $TOKEN"
```

### Listar Meus Personagens

```bash
curl http://localhost:8080/api/v1/characters/my \
  -H "Authorization: Bearer $TOKEN"
```

### Criar Personagem

#### Warrior (Guerreiro)
```bash
curl -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gimli",
    "class": "warrior",
    "description": "Anão guerreiro de Erebor",
    "strength": 25,
    "intelligence": 10,
    "agility": 12
  }'
```
**Stats calculados:** Health = 100 + (25 × 5) = 225, Mana = 50

#### Mage (Mago)
```bash
curl -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Saruman",
    "class": "mage",
    "description": "Mago branco corrompido",
    "strength": 8,
    "intelligence": 30,
    "agility": 10
  }'
```
**Stats calculados:** Health = 100, Mana = 50 + (30 × 5) = 200

#### Ranger (Monteiro)
```bash
curl -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Faramir",
    "class": "ranger",
    "description": "Capitão de Gondor",
    "strength": 16,
    "intelligence": 15,
    "agility": 20
  }'
```
**Stats calculados:** Health = 100 + (20 × 3) = 160, Mana = 50 + (15 × 2) = 80

#### Rogue (Ladrão)
```bash
curl -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Bilbo",
    "class": "rogue",
    "description": "O hobbit ladrão",
    "strength": 10,
    "intelligence": 18,
    "agility": 22
  }'
```
**Stats calculados:** Health = 100 + (22 × 4) = 188, Mana = 50

#### Cleric (Clérigo)
```bash
curl -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Elrond",
    "class": "cleric",
    "description": "Senhor élfico de Rivendell",
    "strength": 12,
    "intelligence": 28,
    "agility": 14
  }'
```
**Stats calculados:** Health = 100 + (12 × 2) = 124, Mana = 50 + (28 × 4) = 162

### Atualizar Personagem

```bash
# Atualizar nome e força
curl -X PUT http://localhost:8080/api/v1/characters/CHAR_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gimli Filho de Glóin",
    "strength": 30
  }'

# Atualizar apenas descrição
curl -X PUT http://localhost:8080/api/v1/characters/CHAR_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Lorde das Cavernas Cintilantes"
  }'
```

> **Nota:** Apenas o dono do personagem pode atualizá-lo.

### Deletar Personagem

```bash
curl -X DELETE http://localhost:8080/api/v1/characters/CHAR_ID \
  -H "Authorization: Bearer $TOKEN"
```

> **Nota:** Soft delete - o personagem não é removido do banco, apenas marcado como deletado.

---

## 🔄 Script de Teste Completo

Salve como `test-api.sh` e execute com `bash test-api.sh`:

```bash
#!/bin/bash

set -e

echo "🎮 Testando API de Personagens"
echo "================================"
echo ""

# 1. Registrar e obter token
echo "📝 [1/7] Registrando usuário..."
TIMESTAMP=$(date +%s)
RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"test${TIMESTAMP}@example.com\",
    \"username\": \"test${TIMESTAMP}\",
    \"password\": \"senha123\",
    \"full_name\": \"Test User\"
  }")

TOKEN=$(echo $RESPONSE | jq -r '.token')
USERNAME=$(echo $RESPONSE | jq -r '.user.username')
echo "✅ Usuário criado: $USERNAME"
echo "🔑 Token: ${TOKEN:0:20}..."
echo ""

# 2. Criar personagem Warrior
echo "⚔️  [2/7] Criando Warrior..."
WARRIOR=$(curl -s -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Thorin",
    "class": "warrior",
    "description": "Rei sob a Montanha",
    "strength": 24,
    "intelligence": 12,
    "agility": 14
  }')

WARRIOR_ID=$(echo $WARRIOR | jq -r '.id')
WARRIOR_HEALTH=$(echo $WARRIOR | jq -r '.health')
echo "✅ Warrior criado - Health: $WARRIOR_HEALTH"
echo ""

# 3. Criar personagem Mage
echo "🧙 [3/7] Criando Mage..."
MAGE=$(curl -s -X POST http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Radagast",
    "class": "mage",
    "description": "O castanho",
    "strength": 7,
    "intelligence": 26,
    "agility": 11
  }')

MAGE_MANA=$(echo $MAGE | jq -r '.mana')
echo "✅ Mage criado - Mana: $MAGE_MANA"
echo ""

# 4. Listar meus personagens
echo "📋 [4/7] Listando meus personagens..."
MY_CHARS=$(curl -s http://localhost:8080/api/v1/characters/my \
  -H "Authorization: Bearer $TOKEN")
CHAR_COUNT=$(echo $MY_CHARS | jq 'length')
echo "✅ Total de personagens: $CHAR_COUNT"
echo ""

# 5. Buscar por ID
echo "🔍 [5/7] Buscando Warrior por ID..."
CHAR_DETAIL=$(curl -s http://localhost:8080/api/v1/characters/$WARRIOR_ID \
  -H "Authorization: Bearer $TOKEN")
CHAR_NAME=$(echo $CHAR_DETAIL | jq -r '.name')
echo "✅ Encontrado: $CHAR_NAME"
echo ""

# 6. Atualizar personagem
echo "✏️  [6/7] Atualizando força do Warrior..."
UPDATED=$(curl -s -X PUT http://localhost:8080/api/v1/characters/$WARRIOR_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "strength": 30
  }')

NEW_HEALTH=$(echo $UPDATED | jq -r '.health')
echo "✅ Força atualizada - Nova Health: $NEW_HEALTH"
echo ""

# 7. Deletar personagem
echo "🗑️  [7/7] Deletando Warrior..."
curl -s -X DELETE http://localhost:8080/api/v1/characters/$WARRIOR_ID \
  -H "Authorization: Bearer $TOKEN"
echo "✅ Warrior deletado"
echo ""

# Verificar estado final
echo "📊 Estado final..."
FINAL_CHARS=$(curl -s http://localhost:8080/api/v1/characters/my \
  -H "Authorization: Bearer $TOKEN")
FINAL_COUNT=$(echo $FINAL_CHARS | jq 'length')
echo "✅ Personagens restantes: $FINAL_COUNT"
echo ""

echo "🎉 Teste completo finalizado com sucesso!"
```

---

## 💡 Dicas úteis com jq

```bash
# Ver apenas nomes dos personagens
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" | jq '.[].name'

# Contar total de personagens
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" | jq 'length'

# Filtrar apenas warriors
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" | jq '.[] | select(.class == "warrior")'

# Ver stats de todos
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" | jq '.[] | {name, class, health, mana}'

# Personagem com maior health
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer $TOKEN" | jq 'max_by(.health)'
```

---

## 🚨 Tratamento de Erros

### Sem token
```bash
curl http://localhost:8080/api/v1/characters
# Resposta: {"error": "token não fornecido"}
```

### Token inválido
```bash
curl http://localhost:8080/api/v1/characters \
  -H "Authorization: Bearer token_invalido"
# Resposta: {"error": "token inválido ou expirado"}
```

### Limite de personagens (máx 3 por usuário)
```bash
# Após criar 3 personagens, o 4º retorna erro
# Resposta: {"error": "você atingiu o limite de 3 personagens"}
```

### Tentar editar personagem de outro usuário
```bash
# Resposta: {"error": "você não tem permissão para editar este personagem"}
```

### Email/username duplicado
```bash
# Resposta: {"error": "email já está em uso"}
# ou: {"error": "username já está em uso"}
```

---

## 📚 Referências

- [README.md](README.md) - Documentação completa
- [Makefile](Makefile) - Comandos de desenvolvimento
- Endpoints: http://localhost:8080/
