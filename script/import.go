package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"ilyboc/exam/data"
	"ilyboc/exam/logger"
	"ilyboc/exam/models"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// DummyJSON API response structures
type DimensionsAPI struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Depth  float64 `json:"depth"`
}

type ReviewAPI struct {
	Rating        int    `json:"rating"`
	Comment       string `json:"comment"`
	Date          string `json:"date"`
	ReviewerName  string `json:"reviewerName"`
	ReviewerEmail string `json:"reviewerEmail"`
}

type MetaAPI struct {
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Barcode   string `json:"barcode"`
	QRCode    string `json:"qrCode"`
}

type ProductAPI struct {
	ID                   int           `json:"id"`
	Title                string        `json:"title"`
	Description          string        `json:"description"`
	Category             string        `json:"category"`
	Price                float64       `json:"price"`
	DiscountPercentage   float64       `json:"discountPercentage"`
	Rating               float64       `json:"rating"`
	Stock                int           `json:"stock"`
	Tags                 []string      `json:"tags"`
	Brand                string        `json:"brand"`
	SKU                  string        `json:"sku"`
	Weight               float64       `json:"weight"`
	Dimensions           DimensionsAPI `json:"dimensions"`
	WarrantyInformation  string        `json:"warrantyInformation"`
	ShippingInformation  string        `json:"shippingInformation"`
	AvailabilityStatus   string        `json:"availabilityStatus"`
	Reviews              []ReviewAPI   `json:"reviews"`
	ReturnPolicy         string        `json:"returnPolicy"`
	MinimumOrderQuantity int           `json:"minimumOrderQuantity"`
	Meta                 MetaAPI       `json:"meta"`
	Images               []string      `json:"images"`
	Thumbnail            string        `json:"thumbnail"`
}

type ProductsResponse struct {
	Products []ProductAPI `json:"products"`
	Total    int          `json:"total"`
	Skip     int          `json:"skip"`
	Limit    int          `json:"limit"`
}

type CategoryAPI struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Database connection
func connectDB() (*sql.DB, error) {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: No .env file found: %v", err)
	}

	// Get connection string from environment or use default
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("mysql", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// Fetch products from DummyJSON API
func fetchProducts(limit, skip int) (*ProductsResponse, error) {
	url := fmt.Sprintf("https://dummyjson.com/products?limit=%d&skip=%d", limit, skip)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch products: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var productsResp ProductsResponse
	if err := json.Unmarshal(body, &productsResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return &productsResp, nil
}

// Fetch categories from DummyJSON API
func fetchCategories() ([]CategoryAPI, error) {
	url := "https://dummyjson.com/products/categories"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch categories: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var categories []CategoryAPI
	if err := json.Unmarshal(body, &categories); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return categories, nil
}

// Import categories from DummyJSON API
func importCategories(repo *data.ProductRepository) error {
	log.Println("Fetching categories from DummyJSON API...")

	categories, err := fetchCategories()
	if err != nil {
		return fmt.Errorf("failed to fetch categories: %w", err)
	}

	log.Printf("Found %d categories, importing...", len(categories))

	importedCount := 0
	for _, apiCategory := range categories {
		// Check if category already exists
		existing, err := repo.GetCategoryBySlug(apiCategory.Slug)
		if err == nil && existing != nil {
			log.Printf("Category already exists: %s - %s", apiCategory.Slug, apiCategory.Name)
			continue
		}

		// Create category model
		category := &models.Category{
			Slug: apiCategory.Slug,
			Name: apiCategory.Name,
			URL:  &apiCategory.URL,
		}

		// Insert category
		if err := repo.CreateCategory(category); err != nil {
			log.Printf("Error creating category %s: %v", apiCategory.Slug, err)
			continue
		}

		log.Printf("Created category: %s - %s (ID: %d)", category.Slug, category.Name, category.ID)
		importedCount++
	}

	log.Printf("Categories import completed! Total categories imported: %d", importedCount)
	return nil
}

// Removed - now using ProductRepository.GetCategoryBySlug
// Removed - now using ProductRepository.ProductExists

// Convert API product to database model
func convertAPIToProduct(apiProduct ProductAPI, categoryID int) *models.Product {
	createdAt, _ := time.Parse(time.RFC3339, apiProduct.Meta.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, apiProduct.Meta.UpdatedAt)

	return &models.Product{
		ID:                   apiProduct.ID,
		Title:                apiProduct.Title,
		Description:          &apiProduct.Description,
		CategoryID:           &categoryID,
		Price:                &apiProduct.Price,
		DiscountPercentage:   &apiProduct.DiscountPercentage,
		Rating:               &apiProduct.Rating,
		Stock:                &apiProduct.Stock,
		Brand:                &apiProduct.Brand,
		SKU:                  &apiProduct.SKU,
		Weight:               &apiProduct.Weight,
		Width:                &apiProduct.Dimensions.Width,
		Height:               &apiProduct.Dimensions.Height,
		Depth:                &apiProduct.Dimensions.Depth,
		WarrantyInformation:  &apiProduct.WarrantyInformation,
		ShippingInformation:  &apiProduct.ShippingInformation,
		AvailabilityStatus:   &apiProduct.AvailabilityStatus,
		ReturnPolicy:         &apiProduct.ReturnPolicy,
		MinimumOrderQuantity: &apiProduct.MinimumOrderQuantity,
		CreatedAt:            &createdAt,
		UpdatedAt:            &updatedAt,
		Barcode:              &apiProduct.Meta.Barcode,
		QRCode:               &apiProduct.Meta.QRCode,
		Thumbnail:            &apiProduct.Thumbnail,
	}
}

// Convert API reviews to database models
func convertAPIReviews(reviews []ReviewAPI) []models.ProductReview {
	result := make([]models.ProductReview, 0, len(reviews))
	for _, review := range reviews {
		reviewDate, _ := time.Parse(time.RFC3339, review.Date)
		result = append(result, models.ProductReview{
			Rating:        &review.Rating,
			Comment:       &review.Comment,
			ReviewDate:    &reviewDate,
			ReviewerName:  &review.ReviewerName,
			ReviewerEmail: &review.ReviewerEmail,
		})
	}
	return result
}

// Upsert product (insert or update)
func upsertProduct(repo *data.ProductRepository, apiProduct ProductAPI) error {
	// Get category by slug
	category, err := repo.GetCategoryBySlug(apiProduct.Category)
	if err != nil {
		log.Printf("Warning: category not found for slug '%s', skipping product %d", apiProduct.Category, apiProduct.ID)
		return err
	}

	// Convert API product to database model
	product := convertAPIToProduct(apiProduct, category.ID)

	// Check if product exists
	exists, err := repo.ProductExists(product.ID)
	if err != nil {
		return fmt.Errorf("failed to check if product exists: %w", err)
	}

	// Insert or update product
	if exists {
		if err := repo.UpdateProduct(product); err != nil {
			return fmt.Errorf("failed to update product %d: %w", product.ID, err)
		}
		log.Printf("Updated product: %d - %s", product.ID, product.Title)
	} else {
		if err := repo.CreateProduct(product); err != nil {
			return fmt.Errorf("failed to insert product %d: %w", product.ID, err)
		}
		log.Printf("Inserted product: %d - %s", product.ID, product.Title)
	}

	// Sync related data
	// if err := repo.SyncProductTags(product.ID, apiProduct.Tags); err != nil {
	// 	return fmt.Errorf("failed to sync tags for product %d: %w", product.ID, err)
	// }

	if err := repo.SyncProductImages(product.ID, apiProduct.Images); err != nil {
		return fmt.Errorf("failed to sync images for product %d: %w", product.ID, err)
	}

	// Convert and sync reviews
	// reviews := convertAPIReviews(apiProduct.Reviews)
	// if err := repo.SyncProductReviews(product.ID, reviews); err != nil {
	// 	return fmt.Errorf("failed to sync reviews for product %d: %w", product.ID, err)
	// }

	return nil
}

// Import products with pagination and multithreading
func importProducts(repo *data.ProductRepository, limit int) error {
	skip := 0
	var totalProcessed int64 = 0
	var totalErrors int64 = 0

	// Number of concurrent workers
	const numWorkers = 10

	for {
		log.Printf("Fetching products with limit=%d, skip=%d", limit, skip)

		productsResp, err := fetchProducts(limit, skip)
		if err != nil {
			return fmt.Errorf("failed to fetch products: %w", err)
		}

		if len(productsResp.Products) == 0 {
			log.Println("No more products to process")
			break
		}

		log.Printf("Processing %d products (total available: %d)", len(productsResp.Products), productsResp.Total)

		// Create channels for distributing work
		productChan := make(chan ProductAPI, len(productsResp.Products))
		var wg sync.WaitGroup

		// Start worker goroutines
		for i := 0; i < numWorkers; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for product := range productChan {
					if err := upsertProduct(repo, product); err != nil {
						log.Printf("[Worker %d] Error upserting product %d: %v", workerID, product.ID, err)
						atomic.AddInt64(&totalErrors, 1)
					} else {
						atomic.AddInt64(&totalProcessed, 1)
					}
				}
			}(i)
		}

		// Send products to workers
		for _, product := range productsResp.Products {
			productChan <- product
		}
		close(productChan)

		// Wait for all workers to finish
		wg.Wait()

		log.Printf("Batch completed. Processed: %d, Errors: %d",
			atomic.LoadInt64(&totalProcessed), atomic.LoadInt64(&totalErrors))

		// Move to next page
		skip += limit

		// Check if we've processed all products
		if skip >= productsResp.Total {
			log.Println("Reached end of product list")
			break
		}
	}

	log.Printf("Import completed! Total products processed: %d, Total errors: %d",
		atomic.LoadInt64(&totalProcessed), atomic.LoadInt64(&totalErrors))
	return nil
}

func main() {
	log.Println("Starting product import from DummyJSON API...")

	// Connect to database
	db, err := connectDB()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	log.Println("Connected to database successfully")

	// Create logger
	appLogger, err := logger.NewLogger("import.log")
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer appLogger.Close()

	// Create product repository
	repo, err := data.NewProductRepository(db, appLogger)
	if err != nil {
		log.Fatalf("Failed to create product repository: %v", err)
	}

	// Import categories first
	log.Println("\n=== Step 1: Importing Categories ===")
	if err := importCategories(repo); err != nil {
		log.Fatalf("Categories import failed: %v", err)
	}

	// Import products with pagination (30 products per page)
	log.Println("\n=== Step 2: Importing Products ===")
	if err := importProducts(repo, 30); err != nil {
		log.Fatalf("Products import failed: %v", err)
	}

	log.Println("\n=== Import completed successfully! ===")
}
