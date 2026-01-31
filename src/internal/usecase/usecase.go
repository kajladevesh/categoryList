package usecase

import (
	"categorylist/src/internal/adaptors/external"
	"categorylist/src/internal/adaptors/persistance"
	"categorylist/src/pkg/productdetails"
	"context"
	"fmt"
	"sync"
)

type CategoryUsecase struct {
	client *external.Client
	repo   *persistance.UserRepo
}

func NewCategoryUsecase(client *external.Client, repo *persistance.UserRepo) *CategoryUsecase {
	return &CategoryUsecase{
		client: client,
		repo:   repo,
	}
}

// Get all category names
func (u *CategoryUsecase) GetAllCategories(ctx context.Context) ([]string, error) {

	categories, err := u.client.FetchCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch categories: %w", err)
	}

	return categories, nil
}

func (u *CategoryUsecase) GetProductsForCategories(ctx context.Context, categories []string) ([]external.ProductSummary, error) {
	var summaries []external.ProductSummary
	var wg sync.WaitGroup
	var mu sync.Mutex
	errCh := make(chan error, len(categories))

	for _, cat := range categories {
		wg.Add(1)
		go func(category string) {
			defer wg.Done()
			products, err := u.client.FetchCategoryProducts(ctx, category)
			if err != nil {
				errCh <- err
				return
			}

			for _, product := range products {
				summary := productdetails.ExtractProductSummary(product)
				mu.Lock()
				summaries = append(summaries, summary)
				mu.Unlock()
			}
		}(cat)
	}

	wg.Wait()
	close(errCh)

	if len(errCh) > 0 {
		return summaries, <-errCh
	}

	return summaries, nil
}

func (u *CategoryUsecase) GetAllProductSummaries(ctx context.Context) ([]external.ProductSummary, error) {
	products, err := u.client.FetchProducts()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch products: %w", err)
	}

	var summaries []external.ProductSummary
	for _, product := range products {
		summary := productdetails.ExtractProductSummary(product)
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func (u *CategoryUsecase) GetProductByID(ctx context.Context, id int) (external.ProductSummary, error) {
	product, err := u.client.FetchProductByID(id)
	if err != nil {
		return external.ProductSummary{}, err
	}

	summary := productdetails.ExtractProductSummary(product)
	return summary, nil
}

//*************************************************

// ---------------------------------------------------
