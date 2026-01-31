package productdetails

import "categorylist/src/internal/adaptors/external"

func ExtractProductSummary(product map[string]interface{}) external.ProductSummary {
	summary := external.ProductSummary{}
	if i, ok := product["id"].(float64); ok {
		summary.Id = i
	}
	if cat, ok := product["category"].(string); ok {
		summary.Category = cat
	}
	if t, ok := product["title"].(string); ok {
		summary.Title = t
	}
	if d, ok := product["description"].(string); ok {
		summary.Description = d
	}
	if p, ok := product["price"].(float64); ok {
		summary.Price = p
	}
	if disPer, ok := product["discountPercentage"].(float64); ok {
		summary.DiscountPercentage = disPer
	}
	if rat, ok := product["rating"].(float64); ok {
		summary.Rating = rat
	}

	return summary
}
