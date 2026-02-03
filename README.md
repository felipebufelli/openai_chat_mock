# Chat Completions Mock (Backend Go)

Backend em Go que implementa um **mock do serviço Chat Completions** (estilo OpenAI): recebe mensagens, mantém histórico por conversa, persiste em SQLite e devolve respostas simuladas.

## 🏗 Arquitetura

- **Clean Architecture (adaptada):** `cmd`, `internal` (domain, service, repository, http, infra), `pkg` (openai DTOs).
- **Endpoint:** `POST /v1/chat/completions`
- **Banco:** SQLite (conversas e mensagens persistidas).

## 📦 Pré-requisitos

- Go 1.21+
- Para build com SQLite: CGO habilitado (e compilador C no sistema, ex.: GCC, ou use Docker).

## 🚀 Instalação e Execução

### Local

```bash
# Baixar dependências
go mod download

# Criar pasta para o banco (opcional; o código cria se não existir)
mkdir -p data

# Executar
go run ./cmd/server
```

Servidor sobe em `http://localhost:8080`.

Variáveis de ambiente:

- `PORT` – porta HTTP (padrão: `8080`)
- `DB_PATH` – caminho do arquivo SQLite (padrão: `./data/chat.db`)

### Docker

```bash
docker build -t chat-completions-mock .
docker run -p 8080:8080 chat-completions-mock
```

**Usar o banco com um cliente SQLite**  
Para abrir o arquivo do banco no cliente enquanto o app roda no Docker, monte um volume para que o SQLite fique em uma pasta do seu PC:

```bash
# Windows 
docker run -p 8080:8080 -v <PROJECT_PATH>\data:/app/data chat-completions-mock

# Linux/macOS
docker run -p 8080:8080 -v $(pwd)/data:/app/data chat-completions-mock
```

O arquivo do banco será `data/chat.db` no seu projeto. No cliente: **Nova conexão** → **SQLite** → **File** → selecione `d:\neoSpace\data\chat.db` (ou o caminho da pasta `data` que você usou).

Para remover o servidor:

```bash
docker rm -f chat-mock
```

## 🛠 APIS

### POST /v1/chat/completions

**Request (exemplo):**

```json
{
  "model": "gpt-4o-mini",
  "conversation_id": "optional-id",
  "messages": [
    { "role": "user", "content": "Olá" }
  ]
}
```

- `conversation_id`: opcional; se omitido, uma nova conversa é criada e o ID retornado pode ser reutilizado.
- `messages`: obrigatório; pelo menos uma mensagem com `role` e `content`.

**Response (exemplo):**

```json
{
  "id": "chatcmpl-123",
  "object": "chat.completion",
  "conversation_id": "conv-abc-123",
  "choices": [
    {
      "index": 0,
      "message": {
        "role": "assistant",
        "content": "Olá! Sou um assistente simulado. Como posso ajudar você hoje?"
      }
    }
  ]
}
```

### Como enviar mensagens na mesma conversa

1. **Primeira chamada** – não envie `conversation_id` (ou envie vazio). A API cria uma conversa nova e devolve o `conversation_id` na resposta.
2. **Chamadas seguintes** – use o mesmo `conversation_id` no body da requisição. O histórico fica no servidor; você pode enviar só a **nova mensagem** do usuário em `messages`.

**Exemplo – continuar a conversa:**

```bash
# 1ª mensagem (inicia conversa)
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-4o-mini","messages":[{"role":"user","content":"Olá"}]}'
# Resposta inclui: "conversation_id": "conv-xxx-xxx"

# 2ª mensagem (mesma conversa – use o conversation_id da resposta anterior)
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-4o-mini","conversation_id":"conv-xxx-xxx","messages":[{"role":"user","content":"Quantas mensagens temos no histórico?"}]}'
```

Substitua `conv-xxx-xxx` pelo valor real de `conversation_id` que veio na primeira resposta.

O mock gera respostas fixas/simuladas com base no conteúdo da última mensagem e no histórico da conversa; **não há uso de IA real nem chamadas externas**.

## 📁 Estrutura do Projeto

```
cmd/server/main.go
internal/
  domain/          conversation.go, message.go
  http/            routes.go
  http/handlers/   chat_handler.go
  service/         chat_service.go
  repository/      conversation_repository.go (interface)
  repository/sqlite/ conversation_repository.go (implementação)
  infra/db/        sqlite.go
pkg/openai/        dto.go
go.mod
Dockerfile
README.md
```

## 👨‍💻 Autor

**Felipe Bufelli**

- GitHub: [@felipebufelli](https://github.com/felipebufelli)

---
## 📄 Licença

Este projeto foi desenvolvido exclusivamente para fins de avaliação técnica no processo seletivo da NeoSpace.
