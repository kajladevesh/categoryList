package handler

import (
	"categorylist/src/internal/adaptors/external"
	customError "categorylist/src/internal/core/errors"
	"categorylist/src/internal/core/user"
	"categorylist/src/internal/usecase"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"time"
)

type UserHandler struct {
	externalClient *external.Client
	userService    user.Service
}

func NewUserHandler(externalClient *external.Client, userService user.Service) *UserHandler {
	return &UserHandler{externalClient: externalClient, userService: userService}
}

type CategoryHandler struct {
	categoryUsecase *usecase.CategoryUsecase
	usecase         *usecase.CategoryUsecase
}

func NewCategoryHandler(categoryUsecase *usecase.CategoryUsecase) *CategoryHandler {
	return &CategoryHandler{
		categoryUsecase: categoryUsecase,
	}
}

type CategoryRequest struct {
	Category []string `json:"category"`
}

func (u *UserHandler) GetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	// Call the external API to get categories
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	categories, err := u.externalClient.FetchCategories(ctx)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch categories: %v", err), http.StatusInternalServerError)
		return
	}

	fmt.Println("Handler executed: categories fetched")

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(categories)
	if err != nil {
		http.Error(w, "Failed to encode categories", http.StatusInternalServerError)
	}
}

//-------------------------------------------------------------------------------------------------------------^^^^^^^^^^^^^^^^^^^^^^^^^^^^^

// geting products of categories using post method and passing category in body

// func (h *CategoryHandler) GetFullProductsFromCategoriesHandler(w http.ResponseWriter, r *http.Request) {
// 	var req struct {
// 		Category []string `json:"category"`
// 	}

// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "Invalid request body", http.StatusBadRequest)
// 		return
// 	}

// 	set := map[string]struct{}{}

// 	for _, category := range req.Category {
// 		set[category] = struct{}{}
// 	}

// 	var categories []string

// 	for category := range set {
// 		categories = append(categories, category)
// 	}

// 	products, err := h.categoryUsecase.GetProductsForCategories(categories)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	if err := json.NewEncoder(w).Encode(products); err != nil {
// 		http.Error(w, "Failed to encode products", http.StatusInternalServerError)
// 	}
// }

//---------------------------------------*********************************************************************************************

// getting products using get method and passing category names in url on postman
func (h *CategoryHandler) GetFullProductsFromCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	// Get "category" parameters from URL, e.g., ?category=beauty&category=vehicle
	categories := r.URL.Query()["category"]
	if len(categories) == 0 {
		http.Error(w, "No category parameters provided", http.StatusBadRequest)
		return
	}

	// Remove duplicates using a set
	set := map[string]struct{}{}
	for _, category := range categories {
		set[category] = struct{}{}
	}

	var uniqueCategories []string
	for category := range set {
		uniqueCategories = append(uniqueCategories, category)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	products, err := h.categoryUsecase.GetProductsForCategories(ctx, uniqueCategories)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(products); err != nil {
		http.Error(w, "Failed to encode products", http.StatusInternalServerError)
	}
}

// Handler to get the product summaries
func (h *CategoryHandler) GetProductsHandler(w http.ResponseWriter, r *http.Request) {
	// Get product summaries
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	productSummaries, err := h.categoryUsecase.GetAllProductSummaries(ctx)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch products: %v", err), http.StatusInternalServerError)
		return
	}

	// Set the response header and return the products in JSON format
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(productSummaries); err != nil {
		http.Error(w, "Failed to encode products", http.StatusInternalServerError)
	}
}

// get products by id
func (h *CategoryHandler) GetProductByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid or missing ID", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	product, err := h.categoryUsecase.GetProductByID(ctx, id)
	if err != nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

//--------------------------------------------------

// type UserHandler struct {
// 	userService user.Service
// }

// func NewUserHandler(userService user.Service) UserHandler {
// 	return UserHandler{userService: userService}
// }

func (u *UserHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var requestData user.User

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	loginResponse, err := u.userService.LoginUser(requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		fmt.Println("Error in login response ")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    loginResponse.AccessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("Content-Type", "application/json")

	// Encode the loginResponse as JSON and write it to the response body
	err = json.NewEncoder(w).Encode(loginResponse)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error encoding response"))
		fmt.Println("Error encoding login response:", err)
		return
	}

}

func (u *UserHandler) HandleAuthentication(w http.ResponseWriter, r *http.Request) {

	// Get the cookie
	cookie, err := r.Cookie("access_token")
	if err != nil {
		http.Error(w, "Access token missing", http.StatusUnauthorized)
		return
	}
	token := cookie.Value

	// Pass token to usecase
	userData, err := u.userService.GetUserByToken(token)
	if err != nil {
		customError.MapAndWriteError(w, err)
		return
	}

	// Respond with user data
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(userData)
	if err != nil {
		customError.MapAndWriteError(w, customError.ErrInternalServer)

		return
	}
}

// ------------------------
func (h *CategoryHandler) UpdateProductTitleHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}

	// Decode the request body into the struct
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Make the GET request to fetch the current product details
	url := fmt.Sprintf("https://dummyjson.com/products/%d", request.ID)
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch product data: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Read the response from the external API
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read API response", http.StatusInternalServerError)
		return
	}

	// Parse the response into a map (or define a struct if necessary)
	var product map[string]interface{}
	if err := json.Unmarshal(body, &product); err != nil {
		http.Error(w, "Failed to parse product data", http.StatusInternalServerError)
		return
	}

	// Update the title of the product
	product["title"] = request.Title

	// Send the updated product back as a response
	updatedProduct, err := json.Marshal(product)
	if err != nil {
		http.Error(w, "Failed to encode updated product data", http.StatusInternalServerError)
		return
	}

	// Respond with the updated product data
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(updatedProduct)
}
