# CRUD de Usuários — Persistência com PostgreSQL

API RESTful em Go para gerenciamento de usuários, desenvolvida como desafio
prático do treinamento de Go da Rocketseat.

Esta é a **segunda parte** do desafio ("Adicionando Persistência"): a camada de
acesso a dados, antes um `map` em memória, foi **refatorada para persistir os
dados em um banco PostgreSQL** usando o driver [`pgx/v5`](https://github.com/jackc/pgx).
Os endpoints, os formatos de request/response e os status codes permanecem
**exatamente iguais** aos da versão em memória — apenas a store mudou.

> ✅ **Persistência real:** os dados agora **sobrevivem a reinícios do
> servidor**. Reiniciar o processo não apaga mais os usuários — eles ficam
> gravados no volume do PostgreSQL.

---

## 🛠️ Tecnologias

- **Go 1.21+** — `net/http`, `encoding/json`, `log/slog`, `context`
- **[go-chi/chi/v5](https://github.com/go-chi/chi)** — roteador HTTP e middlewares
- **[jackc/pgx/v5](https://github.com/jackc/pgx)** — driver PostgreSQL e `pgxpool` (pool de conexões)
- **[google/uuid](https://github.com/google/uuid)** — geração de IDs (UUID)
- **PostgreSQL 16** — banco de dados, executado via Docker Compose
- **slog** — logging estruturado em JSON (biblioteca padrão)

---

## 📋 Pré-requisitos

- [Go 1.21 ou superior](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) e **Docker Compose** (para subir o PostgreSQL)
- Git (para clonar o repositório)

Verifique suas versões:

```bash
go version
docker --version
docker compose version
```

---

## 🚀 Como rodar

```bash
# 1. Suba o banco de dados PostgreSQL (em segundo plano)
docker compose up -d

# 2. Copie o arquivo de exemplo de variáveis de ambiente e ajuste se necessário
cp .env.example .env

# 3. Baixe as dependências
go mod tidy

# 4. Compile (opcional, para validar)
go build ./...

# 5. Execute o servidor
go run main.go
```

O servidor sobe em **`http://localhost:8080`**. Você verá no terminal:

```json
{"time":"...","level":"INFO","msg":"connected to database","host":"localhost","db":"crud_db"}
{"time":"...","level":"INFO","msg":"server started","port":8080}
```

Para parar o servidor, pressione `Ctrl+C`. Para parar o banco:

```bash
docker compose down            # para o container (mantém os dados no volume)
docker compose down -v         # para o container e APAGA o volume de dados
```

### Variáveis de ambiente

A conexão é configurada inteiramente por variáveis de ambiente. Se não forem
definidas, a aplicação usa os padrões abaixo (que batem com o `docker-compose.yml`),
então `go run main.go` funciona sem exportar nada:

| Variável      | Padrão      | Descrição                       |
| ------------- | ----------- | ------------------------------- |
| `DB_HOST`     | `localhost` | Host do PostgreSQL              |
| `DB_PORT`     | `5432`      | Porta do PostgreSQL             |
| `DB_USER`     | `crud_user` | Usuário do banco                |
| `DB_PASSWORD` | `crud_pass` | Senha do banco                  |
| `DB_NAME`     | `crud_db`   | Nome do banco                   |

> O arquivo `.env` (com segredos reais) está no `.gitignore` e **não é
> versionado**. Apenas o `.env.example` é commitado.

---

## 📦 Estrutura do projeto

```
crud-em-memoria/
├── main.go                         # Ponto de entrada: env, pool, router, middlewares e servidor
├── docker-compose.yml              # PostgreSQL 16 local
├── .env.example                    # Modelo das variáveis de ambiente (versionado)
├── internal/
│   ├── user/
│   │   ├── user.go                 # Struct User, alias ID e a INTERFACE Store
│   │   ├── db.go                   # Config, DSN, pool (pgxpool) e criação do schema
│   │   ├── postgres_store.go       # PostgresStore: implementação com PostgreSQL
│   │   └── memory_store.go         # InMemoryStore: implementação em memória (referência/testes)
│   └── handler/
│       ├── user_handler.go         # Handlers HTTP de todos os endpoints + validação
│       └── response.go             # Helpers de resposta JSON (writeJSON / writeError)
├── go.mod
├── go.sum
├── README.md
└── RELATORIO.md                    # Relatório de desenvolvimento
```

- **`internal/user`** — camada de domínio e persistência. `Store` é uma
  **interface**; `PostgresStore` e `InMemoryStore` são duas implementações.
- **`internal/handler`** — camada HTTP: decodifica o corpo, valida, chama a
  store e responde. O handler depende da **interface** `user.Store` (injeção de
  dependência), então trocar o backend não exige mudança na lógica dos handlers.

---

## 🧾 Schema de dados

Na inicialização, a aplicação garante que a tabela existe (idempotente):

```sql
CREATE TABLE IF NOT EXISTS users (
    id         TEXT PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name  TEXT NOT NULL,
    biography  TEXT NOT NULL
);
```

Representação JSON do recurso:

```json
{
  "id": "uuid-gerado-automaticamente",
  "first_name": "Ada",
  "last_name": "Lovelace",
  "biography": "Matemática pioneira e a primeira programadora da história."
}
```

| Campo        | Tipo     | Regras                                     |
| ------------ | -------- | ------------------------------------------ |
| `id`         | `uuid`   | Gerado automaticamente pela API            |
| `first_name` | `string` | Obrigatório, mínimo 2 e máximo 20 caracteres |
| `last_name`  | `string` | Obrigatório, mínimo 2 e máximo 20 caracteres |
| `biography`  | `string` | Obrigatório, mínimo 20 e máximo 450 caracteres |

Todas as respostas de erro seguem o formato:

```json
{ "error": "mensagem descritiva do problema" }
```

---

## 🌐 Endpoints

Base: `/api/users`

| Método   | Rota              | Descrição              | Sucesso |
| -------- | ----------------- | ---------------------- | ------- |
| `POST`   | `/api/users`      | Cria um novo usuário   | `201`   |
| `GET`    | `/api/users`      | Lista todos os usuários| `200`   |
| `GET`    | `/api/users/{id}` | Busca um usuário por ID| `200`   |
| `PUT`    | `/api/users/{id}` | Atualiza um usuário    | `200`   |
| `DELETE` | `/api/users/{id}` | Remove um usuário      | `200`   |

### Códigos de status

- `200 OK` — leitura, atualização ou remoção bem-sucedida
- `201 Created` — usuário criado
- `400 Bad Request` — JSON inválido, validação falhou ou UUID malformado na URL
- `404 Not Found` — nenhum usuário com o ID informado
- `500 Internal Server Error` — falha inesperada na store/banco

---

### 1. Criar usuário — `POST /api/users`

```bash
curl -i -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Ada",
    "last_name": "Lovelace",
    "biography": "Matemática pioneira e a primeira programadora da história."
  }'
```

**Resposta `201 Created`:**

```json
{
  "id": "11c9700e-7865-4624-9179-ad1cd4399d79",
  "first_name": "Ada",
  "last_name": "Lovelace",
  "biography": "Matemática pioneira e a primeira programadora da história."
}
```

**Erro de validação `400 Bad Request`:**

```json
{ "error": "first_name must be between 2 and 20 characters" }
```

---

### 2. Listar usuários — `GET /api/users`

```bash
curl -i http://localhost:8080/api/users
```

**Resposta `200 OK`:**

```json
[
  {
    "id": "11c9700e-7865-4624-9179-ad1cd4399d79",
    "first_name": "Ada",
    "last_name": "Lovelace",
    "biography": "Matemática pioneira e a primeira programadora da história."
  }
]
```

> Quando não há usuários, a resposta é um array vazio `[]` (nunca `null`).
> Os resultados são ordenados por `id` (`ORDER BY id`).

---

### 3. Buscar usuário por ID — `GET /api/users/{id}`

```bash
curl -i http://localhost:8080/api/users/11c9700e-7865-4624-9179-ad1cd4399d79
```

**Resposta `200 OK`:**

```json
{
  "id": "11c9700e-7865-4624-9179-ad1cd4399d79",
  "first_name": "Ada",
  "last_name": "Lovelace",
  "biography": "Matemática pioneira e a primeira programadora da história."
}
```

**Não encontrado `404 Not Found`:**

```json
{ "error": "user not found" }
```

**UUID malformado `400 Bad Request`:**

```json
{ "error": "invalid user id" }
```

---

### 4. Atualizar usuário — `PUT /api/users/{id}`

```bash
curl -i -X PUT http://localhost:8080/api/users/11c9700e-7865-4624-9179-ad1cd4399d79 \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Augusta",
    "last_name": "King",
    "biography": "Condessa de Lovelace, matemática e escritora britânica."
  }'
```

**Resposta `200 OK`:**

```json
{
  "id": "11c9700e-7865-4624-9179-ad1cd4399d79",
  "first_name": "Augusta",
  "last_name": "King",
  "biography": "Condessa de Lovelace, matemática e escritora britânica."
}
```

---

### 5. Remover usuário — `DELETE /api/users/{id}`

```bash
curl -i -X DELETE http://localhost:8080/api/users/11c9700e-7865-4624-9179-ad1cd4399d79
```

**Resposta `200 OK` (retorna o usuário removido):**

```json
{
  "id": "11c9700e-7865-4624-9179-ad1cd4399d79",
  "first_name": "Augusta",
  "last_name": "King",
  "biography": "Condessa de Lovelace, matemática e escritora britânica."
}
```

**Não encontrado `404 Not Found`:**

```json
{ "error": "user not found" }
```

---

## ✅ Verificando a persistência

1. Crie um usuário com `POST /api/users`.
2. Pare o servidor com `Ctrl+C`.
3. Suba de novo com `go run main.go`.
4. Faça `GET /api/users` — **o usuário continua lá**.

Diferente da versão em memória, os dados não são perdidos no restart porque
ficam gravados no volume `pg_data` do PostgreSQL.

---

## 🔒 Segurança contra SQL Injection

Nenhuma entrada do usuário é concatenada em string SQL. **Todas** as queries
usam parâmetros posicionais do PostgreSQL (`$1`, `$2`, `$3`...), e o driver
`pgx` envia os valores separados do texto da query:

```go
row := pool.QueryRow(ctx,
    "SELECT id, first_name, last_name, biography FROM users WHERE id = $1",
    id.String())
```

---

## 📄 Licença

Projeto educacional desenvolvido como parte do treinamento de Go da Rocketseat.
