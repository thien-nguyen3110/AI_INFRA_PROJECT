# AgentOps Lite — Go + DynamoDB Agent Infrastructure

A lightweight agent-infrastructure platform for building reliable, observable AI agents with tool-calling orchestration, run tracing, replay capabilities, and budgets.

## Quick Start

### Prerequisites
- Docker Desktop (running)
- Go 1.22+
- Make

### 1. Setup Local Environment

```bash
# Copy environment template
cp .env.example .env

# Start Docker services (DynamoDB Local + Admin UI)
make up

# Create DynamoDB table
make create-table

# Run the API server
make run
```

### 2. Verify

```bash
# Health check
curl http://localhost:8080/healthz
# Expected: {"ok":true}

# View DynamoDB Admin UI
open http://localhost:8001
```

## Project Structure

```
agentops-lite/
├── apps/api/
│   ├── cmd/api/main.go              # Entry point
│   ├── internal/
│   │   ├── http/                    # Handlers, routes, middleware
│   │   ├── agent/                   # Agent definitions
│   │   ├── runner/                  # Orchestration loop
│   │   ├── tools/                   # Tool registry + executors
│   │   ├── store/                   # DynamoDB access layer
│   │   ├── guardrails/              # Budgets, limits
│   │   └── memory/                  # Session + user memory
│   ├── scripts/
│   │   └── create_table.go          # Create DynamoDB table
│   └── go.mod
├── deploy/                          # SAM or Terraform templates (Phase 9)
├── docker-compose.yml
├── .env.example
├── Makefile
└── README.md
```

## Development Phases

### Phase 1: Repo Bootstrap ✓
- [x] Create repository structure
- [x] Go module init
- [x] Docker Compose (DynamoDB Local + Admin UI)
- [ ] Goal: `/healthz` returns `{ ok: true }`

### Phase 2: DynamoDB Design
- Single-table design (AgentOps)
- Entity patterns: Agent, Run, RunEvent, UserMemory
- Create-table script

### Phase 3: Backend API
- Chi router
- Core endpoints: Agents, Runs, Health
- Middleware: Request ID, JSON logging, CORS

### Phase 4: Runner
- Agent execution loop
- LLM provider interface (OpenAI, Mock)
- Tool-calling orchestration

### Phase 5: Tools
- Tool registry
- Tool implementations: http_get, place_search, weather

### Phase 6: Guardrails
- Per-agent limits (max tool calls, max tokens)
- Allowed tools list
- PII masking

### Phase 7: Replay + Observability
- Run replay functionality
- Structured logging

### Phase 8: Product UI (Optional)
- Minimal Vue dashboard

### Phase 9: Production Deployment
- AWS SAM or Terraform
- API Gateway + Lambda + DynamoDB

## API Spec (MVP)

```
GET /healthz                          # Health check
POST /v1/agents                       # Create agent
GET /v1/agents/{id}                   # Get agent
PATCH /v1/agents/{id}                 # Update agent
DELETE /v1/agents/{id}                # Delete agent
POST /v1/runs                         # Start run
GET /v1/runs/{id}                     # Get run summary
GET /v1/runs/{id}/events              # Get run timeline
POST /v1/runs/{id}/replay             # Replay run
```

## Key Features

- **Tool-calling orchestration**: Automatic retry, backoff, and error handling
- **Run tracing**: Full timeline of every step, tool call, and result
- **Replay**: Reproduce exact run timeline with same inputs/config
- **Guardrails**: Per-agent limits on tools, steps, and tokens
- **Budgets**: Per-API-key request rate limits and daily quotas
- **Memory**: Session memory + optional long-term user memory
- **PII-safe auditing**: Mask sensitive data before storing logs

## Commands

```bash
make help                # Show all commands
make up                  # Start Docker services
make down                # Stop Docker services
make run                 # Run API server
make build               # Build binary
make test                # Run tests
make create-table        # Create DynamoDB table (local)
make setup               # Full setup (up + create-table)
```

## Environment Variables

See `.env.example` for all available options:

| Variable | Example | Description |
| --- | --- | --- |
| `APP_ENV` | `local` | Environment (local, staging, prod) |
| `API_PORT` | `8080` | API port |
| `DDB_ENDPOINT` | `http://localhost:8000` | DynamoDB endpoint (local only) |
| `DDB_TABLE` | `AgentOps` | DynamoDB table name |
| `MAX_TOOL_CALLS` | `5` | Max tool calls per run |
| `MAX_TOKENS` | `1200` | Max tokens per run |

## DynamoDB Single-Table Design

**Table:** `AgentOps`

**Keys:**
- `PK` (string): Partition key
- `SK` (string): Sort key
- `GSI1PK`, `GSI1SK`: For time-based queries
- `TTL` (number): Auto-expiry for run events

**Entity Patterns:**
- Agent: `PK=AGENT#<agentId>`, `SK=PROFILE`
- Run: `PK=RUN#<runId>`, `SK=SUMMARY`
- Run Event: `PK=RUN#<runId>`, `SK=EVT#<timestamp>#<seq>`
- User Memory: `PK=USER#<userId>`, `SK=MEM#<key>`

## Next Steps

See [Phase 1 README](./PHASE_1.md) for hands-on walkthrough.

---

**Ready?** Start with:
```bash
make setup
make run
curl http://localhost:8080/healthz
```
