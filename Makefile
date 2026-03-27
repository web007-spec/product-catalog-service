.PHONY: proto build run test test-unit test-e2e lint clean migrate emulator-up emulator-down setup-db

# Environment
SPANNER_EMULATOR_HOST ?= localhost:9010
SPANNER_PROJECT       ?= product-catalog
SPANNER_INSTANCE      ?= main
SPANNER_DATABASE      ?= catalog
GRPC_PORT             ?= 50051

# Proto generation (requires protoc, protoc-gen-go, protoc-gen-go-grpc)
proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/product/v1/product_service.proto

# Build
build:
	go build -o bin/server ./cmd/server

# Run
run: build
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) \
	SPANNER_DATABASE=projects/$(SPANNER_PROJECT)/instances/$(SPANNER_INSTANCE)/databases/$(SPANNER_DATABASE) \
	GRPC_PORT=$(GRPC_PORT) \
	./bin/server

# Tests
test: test-unit test-e2e

test-unit:
	go test -v -count=1 ./internal/app/product/domain/... ./internal/app/product/domain/services/...

test-e2e:
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) \
	SPANNER_DATABASE=projects/$(SPANNER_PROJECT)/instances/$(SPANNER_INSTANCE)/databases/$(SPANNER_DATABASE) \
	go test -v -count=1 -timeout 120s ./tests/e2e/...

# Linting
lint:
	golangci-lint run ./...

# Spanner emulator
emulator-up:
	docker-compose up -d

emulator-down:
	docker-compose down

# Database setup (create instance + database + apply schema)
setup-db:
	@echo "Creating Spanner instance..."
	gcloud config configurations create emulator 2>/dev/null || true
	gcloud config set auth/disable_credentials true
	gcloud config set project $(SPANNER_PROJECT)
	gcloud config set api_endpoint_overrides/spanner http://$(SPANNER_EMULATOR_HOST)/
	gcloud spanner instances create $(SPANNER_INSTANCE) \
		--config=emulator-config --description="Local dev" --nodes=1 2>/dev/null || true
	gcloud spanner databases create $(SPANNER_DATABASE) \
		--instance=$(SPANNER_INSTANCE) 2>/dev/null || true

# Apply migrations
migrate: setup-db
	@echo "Applying migrations..."
	gcloud spanner databases ddl update $(SPANNER_DATABASE) \
		--instance=$(SPANNER_INSTANCE) \
		--ddl="$$(cat migrations/001_initial_schema.sql)"
	@echo "Migrations applied."

# Clean
clean:
	rm -rf bin/
	go clean -cache

# Full dev setup: start emulator, create DB, run migrations
dev: emulator-up
	@echo "Waiting for emulator to start..."
	sleep 3
	$(MAKE) migrate
	@echo "Dev environment ready. Run 'make run' to start the server."
