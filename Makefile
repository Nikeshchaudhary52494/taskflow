.PHONY: proto swagger todo api help

# Generate gRPC code from proto files
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/todo/todo.proto

# Generate swagger documentation
swag: swagger
swagger:
	swag init -g api-gateway/cmd/main.go -d ./ --parseDependency --output docs


# Run the todo-service
todo:
	go run todo-service/cmd/main.go

# Run the api-gateway
api:
	go run api-gateway/cmd/main.go

# Help command to list available targets
help:
	@echo "Available commands:"
	@echo "  make proto        - Generate gRPC code from proto files"
	@echo "  make swagger      - Generate Swagger documentation"
	@echo "  make run-todo     - Run the Todo gRPC service"
	@echo "  make run-gateway  - Run the API Gateway service"
	@echo "  make help         - Show this help message"
