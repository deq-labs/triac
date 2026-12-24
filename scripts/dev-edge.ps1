# scripts\dev-edge.ps1  (local dev values only, no real secrets)
$env:TRIAC_DATABASE_URL = "postgres://triac:triac@localhost:5432/triac?sslmode=disable"
$env:TRIAC_REDIS_URL    = "redis://localhost:6379/0"
go run ./services/edge/cmd/edge