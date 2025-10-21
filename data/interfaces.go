package data

import (
	"ilyboc/exam/models"
)

type ProductStorage interface {
	// Product CRUD operations
	GetProductByID(id int) (models.Product, error)
	CreateProduct(product *models.Product) error
	UpdateProduct(product *models.Product) error
	DeleteProduct(id int) error
	ProductExists(id int) (bool, error)

	// Product queries
	SearchProducts(name string, order string, category *int, limit, offset int) ([]models.Product, error)
	GetProductsPaginated(limit, offset int, categoryID *int) ([]models.Product, int, error)
	GetProducts(limit, offset int) ([]models.Product, error)

	// Category operations
	GetAllCategories() ([]models.Category, error)
	GetCategoryByID(id int) (*models.Category, error)
	GetCategoryBySlug(slug string) (*models.Category, error)

	// Product Image operations
	GetImagesByProductID(productID int) ([]models.ProductImage, error)
	CreateProductImage(image *models.ProductImage) error
	DeleteProductImages(productID int) error
	SyncProductImages(productID int, imageURLs []string) error

	// Tag operations
	// GetOrCreateTag(name string) (*models.Tag, error)
	// GetTagByID(id int) (*models.Tag, error)
	// GetTagsByProductID(productID int) ([]models.Tag, error)
	// SyncProductTags(productID int, tagNames []string) error

	// Product Review operations
	// GetReviewsByProductID(productID int) ([]models.ProductReview, error)
	// CreateProductReview(review *models.ProductReview) error
	// DeleteProductReviews(productID int) error
	// SyncProductReviews(productID int, reviews []models.ProductReview) error
}
