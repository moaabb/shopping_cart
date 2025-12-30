.PHONY: run build seed docker-up docker-down

run:
	go run ./cmd/*.go

build:
	go build -o bin/ecommerce ./cmd/*.go

seed:
	go run ./cmd/seeder/*.go

docker-up:
	docker compose -f ./docker_compose.yaml up 0d 

docker-down:
	docker compose -f ./docker_compose.yaml down

set-up: docker-up seed
    @echo "Setup completed!"