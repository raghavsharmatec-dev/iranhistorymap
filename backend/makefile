init:
	go run cmd/initial_setup/main.go

run:
	go run cmd/iran_dar_gozar_tarikh/main.go

build-app:
	go build -o ./build/iran_dar_gozar_tarikh cmd/iran_dar_gozar_tarikh/main.go

build-init:
	go build -o ./build/init -i cmd/initial_setup/main.go

build-transfer-database:
	go build -o ./build/transfer_database -i cmd/transfer_database/main.go

build-docs:
	apidoc -i ./web/v1 -o ./docs

deploy: build-app build-init build-transfer-database build-docs