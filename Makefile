# Makefile for ecom-tech-test-assignment
# Useful targets: build, run, test, fmt, vet, lint, docker, compose

# Configuration
GO ?= go
PKG := ./cmd/app
BINARY := avito-test-app
OUT_DIR := bin

# On Windows produce .exe and make OUT include it so build/run match
ifeq ($(OS),Windows_NT)
	EXE_EXT := .exe
else
	EXE_EXT :=
endif

OUT := $(OUT_DIR)/$(BINARY)$(EXE_EXT)
LDFLAGS := -s -w
IMAGE ?= $(BINARY)
TAG ?= latest



.PHONY: test  modtidy  compose-up start

test:
	@powershell -NoProfile -ExecutionPolicy Bypass -Command "go test ./... -json | ForEach-Object { $$_ | ConvertFrom-Json } | Where-Object { $$_.Action -in 'pass','fail' } | Format-Table Package,Test,Action -AutoSize"

modtidy:
	$(GO) mod tidy

deps:
	$(GO) mod download


compose-up:
	@echo "Starting services via docker-compose"
	docker-compose up -d --build

compose-down:
	@echo "Stopping services via docker-compose"
	docker-compose down



start: modtidy test compose-up

.DEFAULT_GOAL := help