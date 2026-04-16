include .env
export

run:
	go run main.go

table_up:
	migrate -path migrations -database ${CONN} up

table_down:
	migrate -path migrations -database ${CONN} down

table_fix:
	migrate -path migrations -database ${CONN} force 1