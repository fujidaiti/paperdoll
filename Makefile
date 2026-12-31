-include server/.env
export

# Set up dev environment. Run this command once after cloning.
.PHONY: setup
setup:
	git config core.hooksPath .githooks
	fvm use
	fvm flutter pub get
	go mod tidy
	npm ci

# Start the development infrastructure, or run another Docker Compose command on
# it, given by C. The Compose project is named after the directory of the
# worktree, so that each worktree has its own database.
.PHONY: dev-infra
dev-infra: C = up -d --wait
dev-infra:
	docker compose -p $(notdir $(CURDIR)) -f server/local/docker-compose.yml $(C)

.PHONY: db-migrate
db-migrate:
	go run ./server/cmd/app/main.go migrate up

.PHONY: dev-server
dev-server:
	go run ./server/cmd/app/main.go serve

# Run every E2E test on the device specified by D=<device-id>. The ports differ
# from those of the development servers, so both can run at the same time.
.PHONY: e2e
e2e:
	cd client/e2e && go run ./runner --api-port 8084 --db-port 5434 \
		--smtp-port 1027 --mail-port 8027 --w3stub-port 8083 --device $(D)

.PHONY: build-server-linux-amd64
build-server-linux-amd64:
	GOOS=linux GOARCH=amd64 go build -o build/paperdoll-server-linux-amd64 ./server/cmd/app/main.go
