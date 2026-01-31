package external

import (
	"categorylist/src/internal/core/session"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	baseUrl string
}

func NewClient(baseUrl string) *Client {
	return &Client{
		baseUrl: baseUrl,
	}
}

type ProductSummary struct {
	Id                 float64 `json:"id"`
	Category           string  `json:"category"`
	Title              string  `json:"title"`
	Description        string  `json:"description"`
	Price              float64 `json:"price"`
	DiscountPercentage float64 `json:"discountPercentage"`
	Rating             float64 `json:"rating"`
}

// Fetch categories from the external API
func (c *Client) FetchCategories(ctx context.Context) ([]string, error) {

	resp, err := http.Get(c.baseUrl)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var categories []string
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		return nil, err
	}

	return categories, nil
}

// Fetch details of a specific category
func (c *Client) FetchCategoryProducts(ctx context.Context, category string) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("%s/products/category/%s", c.baseUrl, category)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Products []map[string]interface{} `json:"products"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Products, nil
}

// Fetch all products from dummyjson api
func (c *Client) FetchProducts() ([]map[string]interface{}, error) {
	url := c.baseUrl + "/products"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Products []map[string]interface{} `json:"products"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Products, nil
}

func (c *Client) FetchProductByID(id int) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/products/%d", c.baseUrl, id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch product: %w", err)
	}
	defer resp.Body.Close()

	var product map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, fmt.Errorf("failed to decode product: %w", err)
	}

	return product, nil
}

//-------------------------------------------------------------

type User struct {
	Uid      int    `json:"uid"`
	Username string `json:"username"`
	Password string `json:"password"`
	//Email    string `json:"email"`
}

type Service interface {
	LoginUser(request User) (session.LoginResponse, error)
	GetUserByToken(token string) (session.AuthResponse, error)
}


