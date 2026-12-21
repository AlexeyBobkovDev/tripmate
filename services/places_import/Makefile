# TripMate - places_import development commands
.DEFAULT_GOAL := help

SHELL := /bin/bash

# Load repository-level environment settings when available.
-include ../../.env
export

# The import writes into the route_generator database. From the host, reach it
# through the compose port-forwarder: make route-generator-postgres-port-forward.
DB_HOST ?= 127.0.0.1
DB_PORT ?= $(if $(ROUTE_GENERATOR_EXTERNAL_POSTGRES_PORT),$(ROUTE_GENERATOR_EXTERNAL_POSTGRES_PORT),5433)
CITY ?= Nizhny Novgorod

# Local OSM PBF extract for bulk imports, such as a Geofabrik download.
PBF ?=

# Time window for the cleanup command; CLEANUP_APPLY=1 deletes instead of listing.
CLEANUP_SINCE ?=

# One import run talks to the database of the compose network under a host run.
IMPORT_ENV := ROUTE_GENERATOR_POSTGRES_HOST=$(DB_HOST) ROUTE_GENERATOR_POSTGRES_PORT=$(DB_PORT)

# Arguments passed to the importer; override to change city, bbox, provider or limits.
ARGS ?= -city "$(CITY)"

# Show available places_import commands.
.PHONY: help
help:
	@printf '\n\033[1;36m╔══════════════════════════════════════════════════════════════════╗\033[0m\n'
	@printf '\033[1;36m║                  TripMate · Places Import                        ║\033[0m\n'
	@printf '\033[1;36m╚══════════════════════════════════════════════════════════════════╝\033[0m\n'
	@printf '\n\033[1;33mUSAGE\033[0m\n'
	@printf '  \033[1;32mmake\033[0m or \033[1;32mmake help\033[0m       Show this command reference.\n'
	@printf '\n\033[1;33mGO DEVELOPMENT\033[0m\n'
	@printf '  \033[1;32mfmt\033[0m                           Format Go code and organize imports.\n'
	@printf '  \033[1;32mlint\033[0m                          Run golangci-lint across all packages.\n'
	@printf '\n\033[1;33mTESTING\033[0m\n'
	@printf '  \033[1;32mtest-unit\033[0m                     Run unit tests with the race detector.\n'
	@printf '  \033[1;32mtest-integration\033[0m              Run integration tests (needs PostgreSQL with PostGIS).\n'
	@printf '\n\033[1;33mIMPORT\033[0m\n'
	@printf '  \033[1;32mimport\033[0m                        Import places into the route_generator database.\n'
	@printf '  \033[1;32mdry-run\033[0m                       Fetch and map places, print the report, write nothing.\n'
	@printf '  \033[1;32mbulk-import\033[0m                   Import a local OSM PBF extract: make bulk-import PBF=file.osm.pbf.\n'
	@printf '  \033[1;32mcleanup\033[0m                      List places written after CLEANUP_SINCE; CLEANUP_APPLY=1 deletes them.\n'
	@printf '\n\033[1;33mEXAMPLES\033[0m\n'
	@printf '  make dry-run\n'
	@printf '  make import\n'
	@printf '  make import CITY="Kazan"\n'
	@printf '  make import ARGS='"'"'-city "Nizhny Novgorod" -bbox 56.31,43.99,56.34,44.02 -limit 50'"'"'\n'
	@printf '  make bulk-import PBF=/data/nizhny-novgorod.osm.pbf\n'
	@printf '  make bulk-import PBF=/data/volga-fed.osm.pbf ARGS='"'"'-city "Nizhny Novgorod" -bbox 56.0,43.5,56.5,44.5 -limit 500'"'"'\n'
	@printf '  make cleanup CLEANUP_SINCE=2026-12-20T00:00:00Z\n'
	@printf '\n\033[1;90mRun commands from this service directory. Start the database and its port-forwarder from the repository root first.\033[0m\n\n'

# Format Go files with goimports and gofumpt, like the other services.
.PHONY: fmt
fmt:
	@find . -type f -name '*.go' -print0 | xargs -0 goimports -w
	@gofumpt -w .

# Run the configured linter over every package.
.PHONY: lint
lint:
	@golangci-lint run ./...

# Run the unit suite with the race detector.
.PHONY: test-unit
test-unit:
	@go test -race -count=1 ./...

# Run the integration suite; it skips itself when no database is configured.
.PHONY: test-integration
test-integration:
	@go test -tags=integration -race -count=1 ./...

# Import places into the database using ARGS.
.PHONY: import
import:
	@$(IMPORT_ENV) go run ./cmd/places_import $(ARGS)

# Fetch and map places without touching the database.
.PHONY: dry-run
dry-run:
	@go run ./cmd/places_import -dry-run $(ARGS)

# Stream a local OSM PBF extract into the database. ARGS can add -bbox to
# keep one city of a regional file, -limit for a trial run or -batch N.
.PHONY: bulk-import
bulk-import:
	@test -n "$(PBF)" || { echo 'PBF is required: make bulk-import PBF=/data/region.osm.pbf'; exit 1; }
	@$(IMPORT_ENV) go run ./cmd/places_import -pbf "$(PBF)" $(ARGS)

# List, or with CLEANUP_APPLY=1 delete, the places written after CLEANUP_SINCE.
.PHONY: cleanup
cleanup:
	@test -n "$(CLEANUP_SINCE)" || { echo 'CLEANUP_SINCE is required: make cleanup CLEANUP_SINCE=2026-12-20T00:00:00Z'; exit 1; }
	@$(IMPORT_ENV) go run ./cmd/places_import -cleanup-since "$(CLEANUP_SINCE)" $(if $(CLEANUP_APPLY),-cleanup-apply)
