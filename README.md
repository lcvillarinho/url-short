# URL Shortener

Um encurtador de URL simples em Go (Echo v4 + SQLite via modernc.org/sqlite, sem CGO).

## Rodando

```bash
go run ./cmd/server
```

Variáveis de ambiente:

| Variável  | Default                    | Descrição                       |
|-----------|----------------------------|---------------------------------|
| `PORT`    | `8080`                     | Porta HTTP                      |
| `BASE_URL`| `http://localhost:$PORT`   | Base pública para short URLs    |
| `DB_PATH` | `urlshort.db`              | Caminho do arquivo SQLite       |

## Endpoints

### POST /api/links

Cria um link encurtado. Aceita `url` (obrigatória, http/https) e `alias` (opcional).

```bash
curl -s -X POST http://localhost:8080/api/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com/some/page"}'
# {"code":"AbC1234","url":"https://example.com/some/page","short_url":"http://localhost:8080/AbC1234","clicks":0,"created_at":"..."}
```

Alias customizado:

```bash
curl -s -X POST http://localhost:8080/api/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com","alias":"my-link"}'
```

### GET /:code

Redireciona (302) para a URL original e incrementa o contador de cliques.

```bash
curl -i http://localhost:8080/AbC1234
```

### GET /api/links/:code

Retorna os dados do link com a contagem de cliques e a data de criação.

```bash
curl -s http://localhost:8080/api/links/AbC1234
```

## Testes

```bash
make test   # go test -race ./...
make cover  # relatório de cobertura
```

## Estrutura

- `cmd/server/main.go` — entrypoint, graceful shutdown
- `internal/app` — wiring, rotas, middlewares
- `internal/handler` — HTTP handlers
- `internal/service` — lógica de negócio
- `internal/repository` — interface + implementação SQLite
- `internal/code` — geração de códigos base62
- `internal/validate` — validação de URL e alias
