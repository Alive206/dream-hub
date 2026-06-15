# Dream Insight Service

Dream insight MVP with `go-zero` backend and Web-first frontend that is structured for later mini-program migration.

## Project Layout

- `backend/` - go-zero HTTP service
- `frontend/` - React + Vite Web app
- `Prompt.md` - PRD and API/DB specification
- `Plan.md` - milestones and verification commands
- `Documentation.md` - real-time execution log
- `Implement.md` - autonomous execution loop prompt

## Run Backend

```bash
cd backend
go run .
```

Default address: `http://localhost:8888`.

Auth for local testing:
- `Authorization: Bearer <userId>` or
- `X-User-Id: <userId>`

## Run Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend expects backend API under `/api/v1`.

## Validation Commands

Backend:

```bash
cd backend
go test ./...
go build ./...
```

Lint:

```bash
cd backend
# Windows PowerShell:
$gopath = go env GOPATH
& "$gopath\bin\golangci-lint.exe" run
```

Frontend:

```bash
cd frontend
npm test
npm run lint
npm run build
npm run visual-check
```
