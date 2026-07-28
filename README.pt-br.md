# Go API Reference

### Uma API HTTP com cara de produção, construída para demonstrar práticas de DevOps de ponta a ponta

**Autor:** Kaique Silva — DevOps / Platform Engineering
English version: [README.md](README.md)

Uma API de tarefas pequena e deliberadamente simples, usada como veículo
para demonstrar como estruturo, opero e entrego um serviço em Go: arquitetura
em camadas, logging estruturado, métricas Prometheus, encerramento gracioso,
build de container em múltiplos estágios e um pipeline de CI que bloqueia
mudanças problemáticas. A regra de negócio (uma lista de tarefas em memória)
é intencionalmente trivial — o foco está em tudo que a envolve.

## Por que este projeto existe

A maioria das APIs de portfólio para no "responde a requisições". Esta foi
construída para responder às perguntas que uma revisão de plataforma ou
DevOps de fato faz:

- Como o serviço reporta saúde e prontidão para um orquestrador?
- Como fica uma requisição de ponta a ponta nos logs?
- Como o container é construído, e qual é a superfície de ataque?
- O que o CI bloqueia antes do código chegar na `main`?
- Como o processo encerra sem descartar requisições em andamento?

## Arquitetura em visão geral

```mermaid
flowchart LR
    client[Cliente] --> mux[net/http ServeMux]

    subgraph Cadeia de middlewares
        recover[Recover] --> reqid[Request ID] --> metrics[Metrics] --> reqlog[Request Logger]
    end

    mux --> recover
    reqlog --> handlers[Handlers]

    handlers --> health[Handler de saúde]
    handlers --> tasks[Handler de tarefas]

    tasks --> service[Task service<br/>validação]
    service --> store[(Armazenamento em memória)]

    health -.-> probes[Probes de liveness / readiness]
    metrics -.-> prom[/endpoint metrics]
```

Os handlers dependem da struct `task.Service`, que por sua vez depende da
interface `task.Store`. Trocar o armazenamento em memória por um banco de
dados afeta apenas `cmd/api/main.go` — handlers e regras de negócio não sabem
onde os dados estão armazenados.

## Estrutura do repositório

```
.
├── cmd/
│   └── api/                  # Composition root: monta config, logger, store,
│                              # service, router e server
├── internal/
│   ├── config/                # Configuração via ambiente, com defaults
│   ├── handler/                # Camada HTTP: rotas, middlewares, request/response
│   ├── task/                   # Domínio: modelo, validação, store em memória
│   ├── server/                 # Ciclo de vida do servidor HTTP e shutdown gracioso
│   └── platform/
│       ├── logger/              # Logging estruturado em JSON com slog
│       ├── metrics/              # Instrumentação Prometheus via middleware
│       └── httpx/                 # Helpers HTTP compartilhados
├── .github/workflows/         # CI: lint, testes com cobertura mínima, build, docker build
├── Dockerfile                 # Multi-stage, distroless, execução non-root
├── Makefile                   # Comandos padronizados para desenvolvimento local
└── .golangci.yml              # Configuração de análise estática
```

## API

Todos os endpoints são versionados sob `/api/v1`. As respostas são em JSON.

| Método | Caminho                | Descrição                    |
|--------|-------------------------|-------------------------------|
| GET    | `/healthz`               | Probe de liveness              |
| GET    | `/readyz`                 | Probe de readiness               |
| GET    | `/metrics`                 | Métricas Prometheus                |
| GET    | `/api/v1/tasks`               | Lista todas as tarefas                |
| POST   | `/api/v1/tasks`                 | Cria uma tarefa                          |
| GET    | `/api/v1/tasks/{id}`              | Busca uma tarefa por ID                    |
| PUT    | `/api/v1/tasks/{id}`                | Substitui título/estado de uma tarefa        |
| DELETE | `/api/v1/tasks/{id}`                  | Remove uma tarefa                              |

Exemplo:

```bash
curl -s -X POST localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"escrever o README"}'
```

## O que cada camada demonstra

| Área | Prática |
|---|---|
| [`internal/handler`](internal/handler/) | Composição de middlewares (recovery, request ID, metrics, logging), roteamento por padrão do `net/http` sem router de terceiros |
| [`internal/platform/logger`](internal/platform/logger/) | Logs estruturados em JSON (`log/slog`) em vez de saída não estruturada com `fmt.Println` |
| [`internal/platform/metrics`](internal/platform/metrics/) | Contadores e histogramas Prometheus, rotulados pelo padrão de rota para manter a cardinalidade sob controle |
| [`internal/server`](internal/server/) | Shutdown gracioso orientado por contexto em `SIGINT`/`SIGTERM`, com timeout de drenagem limitado |
| [`internal/task`](internal/task/) | Validação de domínio separada do armazenamento; interface `Store` para tornar a persistência substituível |
| [`Dockerfile`](Dockerfile) | Build em múltiplos estágios gerando binário estático sobre imagem distroless, non-root |
| [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | Lint, testes com race detector e cobertura mínima, e verificação de build Docker, todos obrigatórios antes do merge |

## Executando localmente

Requer Go 1.23 ou superior.

```bash
make run
```

O servidor escuta em `:8080` por padrão. A configuração é inteiramente
orientada por variáveis de ambiente — veja
[`internal/config/config.go`](internal/config/config.go) para a lista
completa de variáveis e seus valores padrão.

## Testes

```bash
make test    # go test ./... -race -cover
make cover   # gera um relatório de cobertura em HTML em coverage.html
```

## Análise estática

```bash
make fmt
make vet
make lint    # requer golangci-lint
```

## Imagem do container

```bash
make docker-build
make docker-run
```

A imagem final é construída a partir de
`gcr.io/distroless/static-debian12:nonroot`: sem shell, sem gerenciador de
pacotes, e o processo roda como usuário sem privilégios.

## Integração contínua

Todo push e pull request contra a `main` executa, em paralelo:
`golangci-lint`, a suíte de testes completa com race detector e um limiar
mínimo de cobertura, um `go build` simples e um build da imagem Docker. O
merge é bloqueado se qualquer uma dessas etapas falhar. Veja
[`.github/workflows/ci.yml`](.github/workflows/ci.yml).

## Decisões de design

- **Biblioteca padrão em primeiro lugar.** O roteamento usa o
  `http.ServeMux` do Go 1.22+, com suporte a métodos e wildcards; o logging
  usa `log/slog`. A única dependência de terceiros é o
  `prometheus/client_golang`, que não tem equivalente na biblioteca padrão.
- **Armazenamento em memória é intencional.** Este é um projeto de
  referência para estrutura de serviço e práticas de entrega, não um
  tutorial de persistência. A interface `Store` é o ponto de extensão onde
  um banco de dados real entraria.
- **Rótulos de métrica por padrão de rota, não por caminho bruto.** As
  métricas de `/api/v1/tasks/{id}` são rotuladas pelo padrão registrado, não
  pelo caminho interpolado, para que IDs de tarefas nunca vazem para a
  cardinalidade de rótulos do Prometheus.

## Contato

Feedback e perguntas são bem-vindos via GitHub Issues neste repositório.
