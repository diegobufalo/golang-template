# golang-template

Template de API REST em Go, baseado no *Standard Go Project Layout*, com um CRUD de exemplo (`User`) funcional de ponta a ponta: handler → service → repository → PostgreSQL, com migrações embarcadas, documentação Swagger e testes.

## Stack

- **Gin** — framework HTTP
- **pgx/v5** — driver PostgreSQL com pool de conexões
- **golang-migrate** — migrações versionadas em `migrations/` (embarcadas no binário via `go:embed`)
- **golang-jwt/v5** — middleware de autenticação pronto (não aplicado por padrão)
- **slog** *(stdlib)* — logging estruturado em JSON
- **swaggo/swag** — Swagger UI em `/swagger/index.html`
- **Testes:** testify + **Testcontainers** (Postgres real)

## Pré-requisitos

- Go 1.26+
- Docker (para o banco local e o Testcontainers)
- Opcional: CLIs `swag` e `migrate` (`make swagger` / `make migrate-up`)

## Como rodar local

```bash
# Sobe tudo (API + Postgres) em containers
docker compose up -d --build

# OU: sobe só o banco e roda a API pelo Go
docker compose up -d db
make run
```

As migrações são aplicadas automaticamente no start (`AUTO_MIGRATE=true`).

- API: http://localhost:8080/api/v1/users
- Swagger UI: http://localhost:8080/swagger/index.html
- Healthcheck: http://localhost:8080/health

## Como rodar os testes

```bash
make test        # unitários + integração (a integração exige Docker rodando)
```

## Variáveis de ambiente

Copie `.env.example` para `.env` e ajuste. Nenhum segredo é commitado.

| Variável | Padrão | Descrição |
|---|---|---|
| `ENV` | `dev` | `dev` ou `prod` (prod ativa o release mode do Gin) |
| `PORT` | `8080` | Porta HTTP |
| `DATABASE_URL` | `postgres://app:app@localhost:5432/app?sslmode=disable` | URL do Postgres |
| `AUTO_MIGRATE` | `true` | Aplica migrações embarcadas no start |
| `JWT_SECRET` | `dev-secret-change-me` | Segredo HS256 — **trocar em produção** |
| `CORS_ALLOWED_ORIGINS` | `*` (somente dev) | Origens liberadas, separadas por vírgula |

## Estrutura

```
├── cmd/api/main.go        # Entry point: config, DI e start do servidor
├── internal/
│   ├── config/            # Env vars e configuração
│   ├── database/          # Pool pgx e execução de migrações
│   ├── domain/            # Entidades, erros sentinela e contratos (sem infra)
│   ├── handler/           # Camada HTTP: binding, validação, status codes
│   ├── middleware/        # Logger slog, CORS, auth JWT
│   ├── repository/postgres/  # Implementação dos contratos do domain
│   ├── server/            # Router e registro de rotas em /api/v1
│   └── service/           # Casos de uso / lógica de aplicação
├── migrations/            # SQL versionado (up/down) + go:embed
├── docs/                  # Spec OpenAPI gerada (make swagger)
└── test/                  # Testes de integração (unitários ficam junto do código)
```

## Convenções

- **Fluxo de dependência:** `handler → service → repository`; interfaces vivem no `domain` (repositório) ou no consumidor (`handler.UserService`). Facilita mocks.
- `context.Context` é sempre o primeiro parâmetro de qualquer I/O.
- Erros de domínio são sentinelas (`domain.ErrEmailTaken`); só o **handler** traduz para HTTP.
- Erros propagados com contexto: `fmt.Errorf("create user: %w", err)`.
- Formato de erro único: `{"status", "error", "message", "timestamp"}`.
- Paginação: `?page=0&size=20` com envelope `{"data", "page", "size", "total"}`.
- Autenticação: `middleware.Auth` pronto — descomente o grupo protegido em `internal/server/router.go`.

## Criando um novo recurso

1. Migração: `make migrate-new name=create_xxx` e escreva o SQL up/down.
2. Entidade + erros + interface do repositório em `internal/domain/`.
3. Implementação do repositório em `internal/repository/postgres/`.
4. Service em `internal/service/` com as regras de negócio.
5. Handler com DTOs (binding tags) e anotações swag; registre as rotas em `internal/server/router.go`.
6. `make swagger` para atualizar a spec.
7. Testes: unitário do service (testify/mock) + handler (httptest) + fluxo em `test/`.
