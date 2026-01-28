# Usar golang alpine para desenvolvimento (com Air)
FROM golang:1.23-alpine

# Instalar dependências necessárias
RUN apk add --no-cache git curl

# Instalar Air para live reload
RUN curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b /usr/local/bin

# Definir diretório de trabalho
WORKDIR /app

# Copiar arquivos de dependências
COPY go.mod go.sum ./

# Download de dependências
RUN go mod download

# Copiar código fonte
COPY . .

# Expor porta
EXPOSE 8080

# Comando padrão - Air para desenvolvimento
CMD ["air"]
