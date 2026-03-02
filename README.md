# Jokenpô API (jokenpo-go)

API REST de Jokenpô (Pedra, Papel e Tesoura) em Go, seguindo **Clean Architecture**, **SOLID** e boas práticas de engenharia de software.

## Arquitetura

- **Domain:** regras puras (entidades `Choice`/`Result`, `Choice.IsValid`, interface `Referee` com `Judge(player, opponent)`), erros centralizados em `pkg/apperrors`.
- **Usecase:** orquestração (`PlayGame.Execute`), sem depender de HTTP ou detalhes de infraestrutura.
- **Infrastructure:** adaptadores (API HTTP, presenter JSON, gerador aleatório com `crypto/rand`).

Todas as dependências são injetadas no `main.go`; nenhuma struct instancia suas próprias dependências.

## Estrutura de pastas

```text
/jokenpo-go
├── cmd/server/main.go          # Entrypoint e injeção de dependências
├── internal/
│   ├── domain/                 # Regras puras (Entities + Domain Service)
│   │   ├── game.go             # Choice, Result, IsValid
│   │   ├── service.go          # Referee, Judge(player, opponent)
│   │   └── game_test.go        # Testes do Referee/Judge (regras de negócio)
│   ├── usecase/                # Orquestração (Aplicação)
│   │   ├── play_game_use_case.go  # Interface PlayGameUseCase e DTOs
│   │   ├── play_game.go           # Execute(ctx, input) (output, error)
│   │   ├── random_choice_provider.go
│   │   └── play_game_test.go      # Testes com stub de RandomChoice
│   └── infrastructure/
│       ├── api/http/           # Handlers, rotas, testes unitários e de integração
│       ├── presenter/          # DTOs de resposta JSON
│       └── random/              # Gerador de jogada do computador (crypto/rand)
├── pkg/
│   ├── apperrors/              # Erros centralizados (ErrInvalidChoice, ErrComputerChoiceFailed, ErrJudgeFailed)
│   ├── config/                 # Configuração (Load de env: PORT, MAX_REQUEST_BODY_BYTES)
│   └── logger/                 # Zap Logger
├── go.mod
└── README.md
```

## Requisitos

- Go 1.21+

## Como rodar

```bash
go run ./cmd/server
```

O servidor sobe em `http://localhost:8080`.

### Configuração (variáveis de ambiente)

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `PORT` | `8080` | Porta HTTP do servidor. |
| `MAX_REQUEST_BODY_BYTES` | `1048576` (1MB) | Tamanho máximo do body da requisição (proteção contra payloads grandes). |
| `GO_ENV` | — | Se `production`, o logger usa saída JSON (NewProduction); caso contrário, modo desenvolvimento. |

## Contrato da API

### `POST /v1/play`

Joga uma partida contra o computador.

**Request:**

```json
{"choice": "pedra"}
```

`choice` deve ser: `"pedra"`, `"papel"` ou `"tesoura"`.

**Response (200 OK):**

```json
{
  "player_choice": "pedra",
  "computer_choice": "tesoura",
  "result": "vitoria",
  "message": "Pedra vence tesoura. Você ganhou!"
}
```

**Valores possíveis de `result`:** `"empate"`, `"vitoria"`, `"derrota"`.

**Erros:**

- `400`: JSON inválido ou `choice` diferente de pedra/papel/tesoura.

### `GET /v1/health` e `GET /v1/ready`

Endpoints de liveness e readiness para Kubernetes e load balancer. Resposta `200 OK` com `{"status":"up"}`.

<details>
<summary>Clique para expandir — executar no terminal (copie o comando)</summary>

```bash
curl http://localhost:8080/v1/health
```

```bash
curl http://localhost:8080/v1/ready
```

</details>

### Exemplos de execução (curl)

**Jogar uma partida (POST /v1/play):**

```bash
curl -X POST http://localhost:8080/v1/play \
  -H "Content-Type: application/json" \
  -d '{"choice": "pedra"}'
```

**Health check:**

```bash
curl -s http://localhost:8080/v1/health
```

**Readiness:**

```bash
curl -s http://localhost:8080/v1/ready
```

## Testes

```bash
go test ./...
```

Testes unitários no domain (Referee/Judge) e no use case; testes de handler e de integração na API HTTP.

## Tecnologias

- **Chi** – roteador HTTP
- **Uber Zap** – logs estruturados (cada partida registra inputs e resultado)
- **crypto/rand** – jogada aleatória do computador