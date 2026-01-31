package routes

import (
	"categorylist/src/internal/adaptors/persistance"
	"categorylist/src/internal/interfaces/input/api/rest/handler"
	"categorylist/src/internal/interfaces/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func InitRoutes(userHandler *handler.UserHandler, categoryHandler *handler.CategoryHandler, userRepo persistance.UserRepo) http.Handler {
	/*r := chi.NewRouter()
	// ---------------------
	r.Post("/login", userHandler.HandleLogin)
	r.Get("/auth/me", userHandler.HandleAuthentication)



	r.Get("/categories", userHandler.GetCategoriesHandler)
	r.Get("/products/details", categoryHandler.GetFullProductsFromCategoriesHandler)
	// r.Post("/products/details", categoryHandler.GetFullProductsFromCategoriesHandler)

	r.Get("/products", categoryHandler.GetProductsHandler)
	r.Get("/product/details", categoryHandler.GetProductByIDHandler)

	*/

	authMiddleware := middleware.NewAuthMiddleware(userRepo)

	r := chi.NewRouter()
	r.Post("/login", userHandler.HandleLogin)
	r.Get("/auth/me", userHandler.HandleAuthentication)

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.Validate)

		r.Get("/categories", userHandler.GetCategoriesHandler)
		r.Get("/products/details", categoryHandler.GetFullProductsFromCategoriesHandler)
		r.Get("/products", categoryHandler.GetProductsHandler)
		r.Get("/product/details", categoryHandler.GetProductByIDHandler)
		r.Put("/product/update-title", categoryHandler.UpdateProductTitleHandler)

	})

	return r
}
