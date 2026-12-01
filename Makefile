.PHONY: build run postgres clean db-connect compose-up compose-down

all: clean postgres

run:
	go run cmd/main.go

postgres:
	docker run -d \
		--name postgres \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=postgres \
		-e POSTGRES_DB=goboard \
		-p 5432:5432 \
		postgres:18.6

clean:
	docker rm -f postgres