package main

import (
	"go-api/cache"
	"go-api/controller"
	"go-api/db"
	"go-api/graph"
	"go-api/repository"
	"go-api/usecase"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
)

func main() {
	// Conectar ao banco de dados
	db.Connect()

	// Conectar ao Redis cache
	cache.Connect()

	// Inicializar repositórios
	userRepo := repository.NewUserRepository(db.DB)
	postRepo := repository.NewPostRepository(db.DB)

	// Inicializar use cases
	userUsecase := usecase.NewUserUsecase(userRepo)
	postUsecase := usecase.NewPostUsecase(postRepo, userRepo)

	// Inicializar controllers
	userController := controller.NewUserController(userUsecase)
	postController := controller.NewPostController(postUsecase)

	// Configurar GraphQL
	graphResolver := &graph.Resolver{
		UserUsecase: userUsecase,
		PostUsecase: postUsecase,
	}
	graphHandler := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: graphResolver}))

	// Configurar servidor
	server := gin.Default()

	// Rota de health check
	server.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// GraphQL endpoints
	server.POST("/graphql", gin.WrapH(graphHandler))
	server.GET("/graphql", gin.WrapH(playground.Handler("GraphQL Playground", "/graphql")))

	// Registrar rotas REST (mantemos ambas)
	userController.RegisterRoutes(server)
	postController.RegisterRoutes(server)

	// Iniciar servidor
	server.Run(":8000")
}
