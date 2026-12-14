# URL Shortener

Uma mini-API de encurtador de URL em Go, com Echo + SQLite (sem CGO) — construída como PoC para testar um modelo local.

## Sobre esta PoC

Este projeto foi montado como uma PoC para testar o modelo **Inkling-2-Mini**,
rodando localmente via [Splash](https://github.com/incoai/splash).

A ideia da PoC era gerar o projeto inteiro num prompt só e observar como o modelo se comporta — se ele consegue arquitetar, testar e documentar de ponta a ponta, ou se trava em detalhes simples.

### Detalhes do modelo e stack
- **Modelo:** `unsloth/Inkling-2-Mini-GGUF:UD-Q4_K_M` (GGUF, ~Q4_K_M)
- **Engine/runtime:** [Splash](https://github.com/incoai/splash) (incoai) —
  inferência local em Apple silicon, via provider `splash`
- **Pi (harness):** provider `splash`, `PI_REASONING_LEVEL=low`
- **Stack do app:** Go 1.25, Echo v4, SQLite (modernc.org/sqlite, sem CGO), testify

### Ambiente local

- **Plataforma:** macOS 26.6.2 (arm64)
- **CPU:** Apple M4 Pro (14 cores)
- **Memória:** 48 GB
- **Engine:** Splash (incoai)

### Medindo o uso desta sessão
- **Duração:** ~13 min (13:11 → 13:24, horário UTC da sessão)
- **Turns do modelo:** 66
- **Tokens por tipo (soma dos 66 turns):**
  - input: ~24,3 mil
  - output: ~39,1 mil
  - reasoning: ~3,7 mil
  - cacheRead: ~2,43 milhões (prefixes cacheados, em grande parte)
  - totalTokens reportado: ~2,49 milhões

Cobertura: 87,2% em `internal/` (84 testes, `go test -race`).

### Prompt original

O prompt completo usado para montar a PoC está em [docs/PROMPT.md](docs/PROMPT.md).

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
