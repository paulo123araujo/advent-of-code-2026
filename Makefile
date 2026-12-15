.PHONY: build run test advent

build:
	@go build -o bin/adventofcode

run: build
	@./bin/adventofcode

test:
	@go test -v ./...

# Uso: make advent day=1 part=1          -> lê internal/day1/input.txt
#      make advent day=1 part=1 dry=1    -> lê internal/day1/test.txt
advent:
	@test -n "$(day)" -a -n "$(part)" || { echo "uso: make advent day=N part=N [dry=1]"; exit 1; }
	@go run . -day=$(day) -part=$(part) $(if $(dry),-dry)
