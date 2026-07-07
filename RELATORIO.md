# Relatório de Desenvolvimento — CRUD em Memória

## 1. Visão geral do projeto

Este projeto é uma **API RESTful em Go** para o gerenciamento de usuários
(operações de CRUD: criar, listar, buscar, atualizar e remover). Foi desenvolvido
como desafio prático do treinamento de Go da Rocketseat, no módulo "Criando uma
API REST".

A característica central é a **ausência de banco de dados**: todos os dados são
mantidos exclusivamente na memória, em um `map` protegido por um `sync.RWMutex`.
O objetivo pedagógico é exercitar os fundamentos de HTTP, JSON, roteamento,
middlewares, logging estruturado e organização de projeto em Go — sem a
complexidade de uma camada de persistência real.

A API expõe cinco endpoints sob o prefixo `/api/users` e roda na porta `8080`.

---

## 2. Decisões técnicas tomadas e justificativas

| Decisão | Justificativa |
| ------- | ------------- |
| **Chi (`go-chi/chi/v5`) como roteador** | Leve, idiomático e 100% compatível com `net/http`. Oferece grupos de rotas (`Route`), parâmetros de URL (`URLParam`) e middlewares prontos (`Logger`, `Recoverer`). |
| **`encoding/json` (sem libs externas)** | Requisito do desafio e suficiente para o escopo; evita dependências desnecessárias. |
| **`map[uuid.UUID]User` + `sync.RWMutex`** | Estrutura de acesso O(1) por ID; o `RWMutex` permite múltiplas leituras concorrentes e escritas exclusivas, garantindo segurança sob concorrência (o servidor HTTP atende cada requisição em uma goroutine). |
| **Injeção de dependência (sem globais)** | O `Store` é criado no `main.go` e injetado no `UserHandler` via campo de struct. Isso facilita testes, evita estado global e deixa as dependências explícitas. |
| **`log/slog` com handler JSON** | Logging estruturado da biblioteca padrão (Go 1.21+), saída em JSON no `os.Stderr`, adequado para observabilidade. |
| **Envelope de erro padronizado `{"error": "..."}`** | Todas as respostas de erro têm o mesmo formato, simplificando o consumo pelo cliente. |
| **Alias `type ID = uuid.UUID`** | Torna assinaturas e o domínio mais legíveis, mantendo compatibilidade total com `uuid.UUID`. |
| **Validação por contagem de *runes* (`utf8.RuneCountInString`)** | Conta caracteres reais (não bytes), tratando corretamente acentos e caracteres multibyte comuns em português. |

---

## 3. Estrutura do projeto explicada arquivo por arquivo

```
crud-em-memoria/
├── main.go
├── internal/
│   ├── user/
│   │   ├── user.go
│   │   └── store.go
│   └── handler/
│       ├── user_handler.go
│       └── response.go
├── go.mod
├── go.sum
├── README.md
└── RELATORIO.md
```

### `main.go` (ponto de entrada)
- Configura o `slog` com handler JSON escrevendo em `os.Stderr` e o define como
  logger padrão.
- Instancia o `Store` em memória e injeta no `UserHandler`.
- Cria o roteador Chi, registra os middlewares `middleware.Logger` e
  `middleware.Recoverer` e monta o grupo de rotas `/api/users`.
- Sobe o servidor em `:8080`, registrando `slog.Info("server started", "port", 8080)`.

### `internal/user/user.go` (domínio)
- Define o alias `type ID = uuid.UUID`.
- Define a struct `User` com as tags JSON (`id`, `first_name`, `last_name`,
  `biography`).

### `internal/user/store.go` (persistência em memória)
- Define a struct `Store` (`map[uuid.UUID]User` + `sync.RWMutex`).
- Expõe o construtor `NewStore()` e o erro sentinela `ErrNotFound`.
- Implementa os métodos CRUD: `FindAll`, `FindByID`, `Insert`, `Update`, `Delete`.

### `internal/handler/user_handler.go` (camada HTTP)
- Define o `UserHandler` (com o campo `*user.Store` injetado) e o construtor
  `NewUserHandler`.
- `RegisterRoutes` monta os cinco endpoints no roteador.
- Implementa os handlers `Create`, `List`, `Get`, `Update`, `Delete`.
- Contém a lógica de validação (`validate`, `checkLength`), a decodificação do
  corpo (`decodeBody`) e o parsing do UUID (`parseID`).

### `internal/handler/response.go` (helpers de resposta)
- `writeJSON` — serializa qualquer valor como JSON, definindo o header
  `Content-Type: application/json` e o status.
- `writeError` — atalho para responder no formato `{"error": "..."}`.

---

## 4. Como cada endpoint foi implementado

Todos os handlers seguem o mesmo fluxo limpo: **decodificar → validar → chamar a
store → responder**.

- **`POST /api/users` (`Create`)** — decodifica o corpo em `User`, valida os três
  campos; em erro de validação/JSON responde `400`. Chama `store.Insert`, que gera
  o UUID; em falha responde `500`. Em sucesso responde `201` com o usuário criado.

- **`GET /api/users` (`List`)** — chama `store.FindAll` e responde `200` com o
  array de usuários (`[]` quando vazio). Em falha, `500`.

- **`GET /api/users/{id}` (`Get`)** — faz o parse do UUID com `uuid.Parse`
  (`400` se malformado). Chama `store.FindByID`; se `ErrNotFound`, responde `404`;
  outra falha, `500`. Sucesso: `200` com o usuário.

- **`PUT /api/users/{id}` (`Update`)** — faz o parse do UUID, decodifica e valida
  o corpo (`400` em erro). Chama `store.Update`; `404` se não encontrado, `500`
  em outra falha. Sucesso: `200` com o usuário atualizado.

- **`DELETE /api/users/{id}` (`Delete`)** — faz o parse do UUID, chama
  `store.Delete`; `404` se não encontrado, `500` em outra falha. Sucesso: `200`
  retornando o usuário removido.

A conversão de erros da store em respostas HTTP é centralizada em
`handleStoreError`, que distingue `ErrNotFound` (→ `404`) de qualquer outra falha
(→ `500`).

---

## 5. Como o armazenamento em memória foi estruturado

```go
type Store struct {
    mu    sync.RWMutex
    users map[uuid.UUID]User
}
```

- O `map` usa o próprio `uuid.UUID` como chave, garantindo busca, atualização e
  remoção em O(1).
- O `sync.RWMutex` protege o acesso concorrente:
  - Métodos de leitura (`FindAll`, `FindByID`) usam `RLock`/`RUnlock`, permitindo
    várias leituras simultâneas.
  - Métodos de escrita (`Insert`, `Update`, `Delete`) usam `Lock`/`Unlock`,
    garantindo exclusividade.
- `Insert` gera o UUID com `uuid.New()` e devolve um ponteiro para o usuário salvo.
- `Update` preserva o `ID` original e substitui apenas os campos mutáveis.
- `Delete` remove a entrada e retorna o usuário removido.
- `FindAll` sempre retorna um slice inicializado (`make(..., 0, len)`), nunca
  `nil`, o que produz `[]` em JSON em vez de `null`.

---

## 6. Como o tratamento de erros foi padronizado

- **Formato único de erro:** toda falha responde com `{"error": "mensagem"}`,
  produzido pelo helper `writeError`.
- **Erro sentinela:** a store retorna `user.ErrNotFound`, verificado nos handlers
  com `errors.Is`. Isso desacopla a store do HTTP — ela não conhece códigos de
  status.
- **Mapeamento de status centralizado:** `handleStoreError` traduz
  `ErrNotFound → 404` e demais erros `→ 500`.
- **Erros de entrada do cliente:** JSON malformado e validação reprovada retornam
  `400`; UUID inválido na URL retorna `400`.
- **Erros inesperados:** são registrados via `slog.Error` (para diagnóstico) e o
  cliente recebe uma mensagem genérica, sem vazar detalhes internos.
- **Resiliência:** o middleware `Recoverer` do Chi converte panics em `500` sem
  derrubar o servidor.

---

## 7. Como a validação foi feita

A validação ocorre na camada de handler, antes de tocar a store:

- A função `validate(User)` verifica, em ordem, `first_name`, `last_name` e
  `biography`, retornando a **primeira** mensagem de problema encontrada (ou string
  vazia se tudo estiver válido).
- `checkLength` aplica `strings.TrimSpace` e usa `utf8.RuneCountInString` para
  contar caracteres reais, validando os intervalos:
  - `first_name`: 2 a 20 caracteres
  - `last_name`: 2 a 20 caracteres
  - `biography`: 20 a 450 caracteres
- Campos vazios (ou só com espaços) geram a mensagem `"<campo> is required"`.
- Qualquer reprovação resulta em `400 Bad Request` com a mensagem no envelope de
  erro.

---

## 8. Bibliotecas utilizadas e por quê

| Biblioteca | Uso | Motivo |
| ---------- | --- | ------ |
| `github.com/go-chi/chi/v5` | Roteamento HTTP, grupos de rotas, parâmetros e middlewares | Leve, idiomático, sobre `net/http`, sem "mágica". |
| `github.com/go-chi/chi/v5/middleware` | `Logger` e `Recoverer` | Log de requisições e recuperação de panics prontos. |
| `github.com/google/uuid` | Geração e parsing de IDs | Implementação madura e amplamente adotada de UUID. |
| `encoding/json` (padrão) | Serialização/desserialização | Requisito do desafio; suficiente para o escopo. |
| `log/slog` (padrão) | Logging estruturado em JSON | Observabilidade com a biblioteca padrão (Go 1.21+). |
| `sync` (padrão) | `RWMutex` | Segurança de acesso concorrente ao `map`. |
| `unicode/utf8` (padrão) | Contagem de *runes* | Validação correta de tamanho com acentuação. |

---

## 9. Dificuldades encontradas e pontos de atenção

- **Concorrência no `map`:** `map` em Go **não** é seguro para acesso concorrente.
  Como o servidor HTTP atende cada requisição em uma goroutine, foi essencial o
  `sync.RWMutex` para evitar *data races*.
- **`nil` vs. array vazio:** um slice `nil` serializa como `null` em JSON. Para
  garantir `[]`, `FindAll` sempre inicializa o slice com `make`.
- **Contagem de caracteres:** usar `len(string)` contaria *bytes*, quebrando a
  validação para textos acentuados. `utf8.RuneCountInString` resolve isso.
- **UUID malformado na URL:** tratado explicitamente com `uuid.Parse`, retornando
  `400` em vez de deixar o erro se propagar.
- **Porta ocupada durante testes:** ao testar manualmente, um processo antigo
  ainda escutando na porta `8080` pode responder no lugar do novo binário. Vale
  encerrar o processo anterior antes de reiniciar o servidor.
- **Semântica do `DELETE`:** conforme a especificação, o `DELETE` retorna `200`
  com o corpo do usuário removido (e não `204 No Content`).

---

## 10. Como testar a API (exemplos curl para cada endpoint)

Com o servidor rodando (`go run main.go`):

```bash
# 1) Criar (201)
curl -i -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Ada","last_name":"Lovelace","biography":"Matemática pioneira e a primeira programadora da história."}'

# 2) Listar (200)
curl -i http://localhost:8080/api/users

# 3) Buscar por ID (200) — troque <id> pelo id retornado na criação
curl -i http://localhost:8080/api/users/<id>

# 4) Atualizar (200)
curl -i -X PUT http://localhost:8080/api/users/<id> \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Augusta","last_name":"King","biography":"Condessa de Lovelace, matemática e escritora britânica."}'

# 5) Remover (200 — retorna o usuário removido)
curl -i -X DELETE http://localhost:8080/api/users/<id>

# --- Casos de erro ---

# Validação reprovada (400)
curl -i -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"first_name":"A","last_name":"B","biography":"curta"}'

# UUID malformado (400)
curl -i http://localhost:8080/api/users/nao-e-um-uuid

# Não encontrado (404)
curl -i http://localhost:8080/api/users/11111111-1111-1111-1111-111111111111
```

Durante o desenvolvimento, todos os endpoints foram exercitados e retornaram os
status esperados: `201`, `200`, `200`, `200`, `200` nos fluxos de sucesso e
`400`/`404` nos fluxos de erro.

---

## 11. Possíveis melhorias futuras

- **Persistência real:** substituir o `map` por um banco (PostgreSQL, SQLite) ou
  arquivo, mantendo a mesma interface da store (padrão *repository*), para não
  perder dados no restart.
- **Testes automatizados:** cobrir a `Store` (testes de unidade) e os handlers
  (`net/http/httptest`) para garantir regressões — os fluxos já foram validados
  manualmente e são facilmente automatizáveis.
- **Autenticação e autorização:** proteger os endpoints com JWT ou API keys.
- **Paginação e filtros** na listagem (`GET /api/users?limit=&offset=`).
- **Validação declarativa** com uma biblioteca como `go-playground/validator`,
  reduzindo código manual.
- **Graceful shutdown:** encerrar o servidor com `http.Server.Shutdown` ao receber
  `SIGINT`/`SIGTERM`, drenando conexões em andamento.
- **Configuração via ambiente:** porta e nível de log configuráveis por variáveis
  de ambiente.
- **Documentação OpenAPI/Swagger** para o contrato da API.
- **Containerização** com Docker para facilitar a execução e o deploy.
