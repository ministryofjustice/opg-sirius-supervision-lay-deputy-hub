build:
	docker compose build --no-cache lay-deputy-hub

build-dev:
	docker compose -f docker-compose.yml -f docker/docker-compose.dev.yml build --no-cache --parallel lay-deputy-hub json-server

build-sirius:
	docker compose -f docker-compose.yml -f docker/docker-compose.sirius.yml build --no-cache --parallel lay-deputy-hub

build-all:
	docker compose build --parallel lay-deputy-hub cypress test-runner json-server

clean:
	docker compose -f docker-compose.yml -f docker/docker-compose.dev.yml down --remove-orphans

dev-up: clean build-dev
	docker compose -f docker-compose.yml -f docker/docker-compose.dev.yml up lay-deputy-hub watch-assets json-server

dev-up-sirius: clean build-sirius
	docker compose -f docker-compose.yml -f docker/docker-compose.sirius.yml up lay-deputy-hub

up-sirius:
	docker compose -f docker-compose.yml -f docker/docker-compose.sirius.yml up lay-deputy-hub

down:
	docker compose down --remove-orphans

go-lint:
	docker compose run --rm go-lint

gosec: setup-directories
	docker compose run --rm gosec

test-results:
	mkdir -p -m 0777 test-results .gocache logs cypress/screenshots

unit-test: test-results
	docker compose run --rm --build test-runner

up: clean build
	docker compose up -d --wait lay-deputy-hub

setup-directories: test-results

cypress: setup-directories clean
	docker compose run --build cypress

cypress-single: setup-directories clean
	docker compose run --rm cypress run --spec e2e/$(SPEC)
