# Agent guide — conosce

Instructions for AI agents (Cursor, Cloud Agents, SDK pipelines) working on this repository.

## Project

Go 1.20 REST API for a training platform (courses, lessons, enrollments, progress). Uses [Gin](https://github.com/gin-gonic/gin). Handlers live in `api/`; config in `config/`; database layer in `database/`.

## Commands

```bash
go mod tidy          # after dependency changes
make server          # run on http://0.0.0.0:8080
make test            # run all tests
make vet             # static analysis
```

CI runs `go vet ./...` and `go test -race -count=1 ./...` on every push and PR.

## Workflow

1. **Pick up** an issue labeled `agent-ready` (or assigned to you).
2. **Branch** from `main`: `agent/issue-<number>-<short-slug>` (e.g. `agent/issue-12-get-users`).
3. **Implement** only what the issue describes; respect "Out of scope".
4. **Test** — add or update tests in the same package (`api/*_test.go`).
5. **Open a PR** using the PR template; link the issue (`Closes #N`).
6. **Wait for CI** — all checks must pass before merge.

Do not commit secrets (`.env`, `env.local`), binaries, or database files.

## Code conventions

- Match existing handler style: bind JSON with `ShouldBindJSON`, return errors via `errorResponse`, use appropriate HTTP status codes.
- Register new routes in `api/server.go`.
- Add request/response types in `api/models.go` when needed.
- Keep changes minimal; do not refactor unrelated code.
- Commit messages: short imperative subject (e.g. `add GET /users handler`).

## Testing

- Place tests next to handlers: `api/<feature>_test.go`.
- Prefer table-driven tests for handlers when practical.
- `api/server_test.go` shows basic patterns for server setup and helpers.

## GitHub labels

Create these on the repository (one-time setup):

| Label | Color | Purpose |
|-------|-------|---------|
| `agent-ready` | `#0E8A16` | Issue is fully specified; safe for an agent to start |
| `needs-spec` | `#FBCA04` | Missing acceptance criteria or context |
| `agent-in-progress` | `#1D76DB` | Agent is actively working on this |
| `pr-opened` | `#5319E7` | Agent opened a PR; awaiting review |

```bash
gh label create agent-ready --color 0E8A16 --description "Ready for agent pickup"
gh label create needs-spec --color FBCA04 --description "Needs clearer spec before agent work"
gh label create agent-in-progress --color 1D76DB --description "Agent is working on this"
gh label create pr-opened --color 5319E7 --description "PR opened by agent"
```

## Issue template

Use **Agent task** when creating work for agents. Required fields:

- **Goal** — one clear outcome
- **Acceptance criteria** — verifiable checklist
- **Context** — files and patterns to follow
- **Out of scope** — explicit boundaries

## What agents should not do

- Force-push to `main` or `master`
- Skip tests or CI
- Add features not listed in the issue
- Commit without user/owner approval unless automation explicitly allows it
