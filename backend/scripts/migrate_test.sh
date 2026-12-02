#!/bin/sh
export DATABASE_URL="${TEST_DATABASE_URL:?set TEST_DATABASE_URL}"
# dùng migrate tool hoặc Bun migration
go run ./cmd/main.go
