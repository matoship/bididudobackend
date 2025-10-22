# bididudobackend

## Go API Server

A Go-based API server implementing user-scoped calendar and presence endpoints lives in `cmd/server`. To run it locally:

```bash
export FIREBASE_PROJECT_ID=your-project-id
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/serviceAccount.json
cd cmd/server
go run .
```

The server exposes endpoints under `/api/v1/users/:uid/...` and publishes Prometheus metrics at `/metrics`.
