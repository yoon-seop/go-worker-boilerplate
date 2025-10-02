APP_ENV ?= development

run:
	APP_ENV=$(APP_ENV) go run ./cmd/worker

build:
	go build -o bin/worker ./cmd/worker

docker-build:
	docker build -t local/go-worker:latest .

docker-run:
	docker run --rm -p 8080:8080 -e APP_ENV=$(APP_ENV) local/go-worker:latest

