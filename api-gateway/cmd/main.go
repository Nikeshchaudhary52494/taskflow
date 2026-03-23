package main

import (
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"todo-app/api-gateway/internal/controllers"
	"todo-app/docs" // Ignore the error here until we run swag init
	"todo-app/proto/todo"
)

// @title           Todo Application API Gateway
// @version         1.0
// @description     This is the API gateway for the Todo application.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /
func main() {
	// Set up a connection to the gRPC server.
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := todo.NewTodoServiceClient(conn)

	todoController := controllers.NewTodoController(c)

	r := gin.Default()

	// Swagger setup
	docs.SwaggerInfo.BasePath = "/"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.POST("/todos", todoController.CreateTodo)
	r.GET("/todos", todoController.GetTodos)
	r.GET("/todos/:id", todoController.GetTodoByID)
	r.PUT("/todos/:id", todoController.UpdateTodo)
	r.DELETE("/todos/:id", todoController.DeleteTodo)

	log.Println("API Gateway listening on :8080")
	r.Run(":8080")
}
