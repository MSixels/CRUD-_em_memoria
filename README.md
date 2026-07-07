# CRUD de Usuários — Em Memória

API RESTful em Go para gerenciamento de usuários, desenvolvida como desafio
prático do treinamento de Go da Rocketseat (módulo "Criando uma API REST").

Não há banco de dados: **todos os dados vivem em um `map` na memória**, protegido
por um `sync.RWMutex`. O foco do projeto são os fundamentos de HTTP, o
tratamento de JSON e uma estrutura de projeto limpa em Go.

> ⚠️ **Armazenamento em memória:** como não existe persistência, **todos os
> usuários são perdidos quando o servidor é reiniciado**. A cada inicialização a
> aplicação começa com a base vazia.

---

## 🛠️ Tecnologias

- **Go 1.21+** — `net/http`, `encoding/json`, `log/slog`
- **[go-chi/chi/v5](https://github.com/go-chi/chi)** — roteador HTTP e middlewares
- **[google/uuid](https://github.com/google/uuid)** — geração de IDs (UUID)
- **slog** — logging estruturado em JSON (biblioteca padrão)

---

## 📋 Pré-requisitos

- [Go 1.21 ou superior](https://go.dev/dl/) instalado
- Git (para clonar o repositório)

Verifique sua versão do Go:

```bash
go version
```

---

## 🚀 Como instalar e executar

```bash
# 1. Clone o repositório
git clone https://github.com/msixel/crud-em-memoria.git
cd crud-em-memoria

# 2. Baixe as dependências
go mod tidy

# 3. Compile (opcional, para validar)
go build ./...

# 4. Execute o servidor
go run main.go
```

O servidor sobe em **`http://localhost:8080`**. Você verá no terminal:

```json
{"time":"...","level":"INFO","msg":"server started","port":8080}
```

Para parar o servidor, pressione `Ctrl+C`.

---

## 📦 Estrutura do projeto

```
crud-em-memoria/
├── main.go                         # Ponto de entrada: router, middlewares, slog e servidor HTTP
├── internal/
│   ├── user/
│   │   ├── user.go                 # Struct User e o alias de tipo ID
│   │   └── store.go                # Store em memória (map + RWMutex + métodos CRUD)
│   └── handler/
│       ├── user_handler.go         # Handlers HTTP de todos os endpoints + validação
│       └── response.go             # Helpers de resposta JSON (writeJSON / writeError)
├── go.mod
├── go.sum
├── README.md
└── RELATORIO.md                    # Relatório de desenvolvimento
```

- **`internal/user`** — camada de domínio e persistência em memória.
- **`internal/handler`** — camada HTTP: decodifica o corpo, valida, chama a
  store e responde. O `Store` é **injetado** no handler (sem variáveis globais).

---

## 🧾 Schema de dados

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
- `500 Internal Server Error` — falha inesperada na store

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

## 🧪 Exemplo com HTTPie

```bash
http POST :8080/api/users first_name=Grace last_name=Hopper \
  biography="Cientista da computação e contra-almirante da Marinha dos EUA."

http :8080/api/users
http :8080/api/users/<id>
http PUT :8080/api/users/<id> first_name=Grace last_name=Hopper \
  biography="Pioneira da programação e criadora do conceito de compilador."
http DELETE :8080/api/users/<id>
```

---

## 📝 Observações sobre o armazenamento em memória

- Os dados residem em um `map[uuid.UUID]User` dentro da struct `Store`.
- O acesso concorrente é protegido por um `sync.RWMutex` (leituras concorrentes,
  escritas exclusivas).
- **Não há persistência:** reiniciar o processo apaga todos os usuários.
- Ideal para fins didáticos e prototipação — não recomendado para produção.

---

## 📄 Licença

Projeto educacional desenvolvido como parte do treinamento de Go da Rocketseat.
