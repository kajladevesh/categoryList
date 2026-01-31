package main

import (
	"categorylist/src/internal/adaptors/external"
	"categorylist/src/internal/adaptors/persistance"
	"categorylist/src/internal/config"
	"categorylist/src/internal/interfaces/input/api/rest/handler"
	"categorylist/src/internal/interfaces/input/api/rest/routes"
	"categorylist/src/internal/usecase"
	"fmt"
	"log"
	"net/http"
)

func main() {

	config, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := persistance.ConnectToDatabase(config)
	if err != nil {
		log.Fatal(err)
	}

	userRepo := persistance.NewUserRepo(db)

	externalAPIClient := external.NewClient(config.Dummy_API)
	categoryUsecase := usecase.NewCategoryUsecase(externalAPIClient, &userRepo)
	userService := usecase.NewUserService(userRepo, config.Dummy_API)

	userHandler := handler.NewUserHandler(externalAPIClient, userService)
	categoryHandler := handler.NewCategoryHandler(categoryUsecase)

	r := routes.InitRoutes(userHandler, categoryHandler, userRepo)

	fmt.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
