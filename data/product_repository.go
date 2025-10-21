package data

import (
	"database/sql"
	"errors"

	"ilyboc/exam/logger"
	"ilyboc/exam/models"

	_ "github.com/go-sql-driver/mysql"
)

type ProductRepository struct {
	db     *sql.DB
	logger *logger.Logger
}

// Factory
func NewProductRepository(db *sql.DB, log *logger.Logger) (*ProductRepository, error) {
	return &ProductRepository{
		db:     db,
		logger: log,
	}, nil
}

var (
	ErrProductNotFound  = errors.New("product not found")
	ErrCategoryNotFound = errors.New("category not found")
	ErrTagNotFound      = errors.New("tag not found")
)

// ============================================================================
// Product CRUD operations
// ============================================================================

func (r *ProductRepository) GetProductByID(id int) (models.Product, error) {
	query := `
		SELECT id, title, description, category_id, price, discount_percentage,
		       rating, stock, brand, sku, weight, width, height, depth,
		       warranty_information, shipping_information, availability_status,
		       return_policy, minimum_order_quantity, created_at, updated_at,
		       barcode, qr_code, thumbnail
		FROM ilyes_products
		WHERE id = ?
	`

	var p models.Product
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.Title, &p.Description, &p.CategoryID, &p.Price, &p.DiscountPercentage,
		&p.Rating, &p.Stock, &p.Brand, &p.SKU, &p.Weight, &p.Width, &p.Height, &p.Depth,
		&p.WarrantyInformation, &p.ShippingInformation, &p.AvailabilityStatus,
		&p.ReturnPolicy, &p.MinimumOrderQuantity, &p.CreatedAt, &p.UpdatedAt,
		&p.Barcode, &p.QRCode, &p.Thumbnail,
	)

	if err == sql.ErrNoRows {
		r.logger.Error("Product not found", ErrProductNotFound)
		return models.Product{}, ErrProductNotFound
	}
	if err != nil {
		r.logger.Error("Failed to query product by ID", err)
		return models.Product{}, err
	}

	// Fetch related data
	if err := r.fetchProductRelations(&p); err != nil {
		return models.Product{}, err
	}

	return p, nil
}

func (r *ProductRepository) CreateProduct(product *models.Product) error {
	// If ID is provided (not 0), insert with explicit ID
	// Otherwise, let the database auto-generate the ID
	var query string
	var result sql.Result
	var err error

	if product.ID != 0 {
		// Insert with explicit ID
		query = `
			INSERT INTO ilyes_products (
				id, title, description, category_id, price, discount_percentage,
				rating, stock, brand, sku, weight, width, height, depth,
				warranty_information, shipping_information, availability_status,
				return_policy, minimum_order_quantity, barcode, qr_code, thumbnail
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`
		result, err = r.db.Exec(query,
			product.ID, product.Title, product.Description, product.CategoryID, product.Price, product.DiscountPercentage,
			product.Rating, product.Stock, product.Brand, product.SKU, product.Weight, product.Width,
			product.Height, product.Depth, product.WarrantyInformation, product.ShippingInformation,
			product.AvailabilityStatus, product.ReturnPolicy, product.MinimumOrderQuantity,
			product.Barcode, product.QRCode, product.Thumbnail,
		)
	} else {
		// Insert without ID (auto-increment)
		query = `
			INSERT INTO ilyes_products (
				title, description, category_id, price, discount_percentage,
				rating, stock, brand, sku, weight, width, height, depth,
				warranty_information, shipping_information, availability_status,
				return_policy, minimum_order_quantity, barcode, qr_code, thumbnail
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`
		result, err = r.db.Exec(query,
			product.Title, product.Description, product.CategoryID, product.Price, product.DiscountPercentage,
			product.Rating, product.Stock, product.Brand, product.SKU, product.Weight, product.Width,
			product.Height, product.Depth, product.WarrantyInformation, product.ShippingInformation,
			product.AvailabilityStatus, product.ReturnPolicy, product.MinimumOrderQuantity,
			product.Barcode, product.QRCode, product.Thumbnail,
		)
	}

	if err != nil {
		r.logger.Error("Failed to create product", err)
		return err
	}

	// Only update the ID if it wasn't explicitly provided
	if product.ID == 0 {
		id, err := result.LastInsertId()
		if err != nil {
			r.logger.Error("Failed to get last insert ID", err)
			return err
		}
		product.ID = int(id)
	}

	return nil
}

func (r *ProductRepository) UpdateProduct(product *models.Product) error {
	query := `
		UPDATE ilyes_products SET
			title = ?, description = ?, category_id = ?, price = ?,
			discount_percentage = ?, rating = ?, stock = ?, brand = ?,
			sku = ?, weight = ?, width = ?, height = ?, depth = ?,
			warranty_information = ?, shipping_information = ?,
			availability_status = ?, return_policy = ?,
			minimum_order_quantity = ?, updated_at = ?, barcode = ?, qr_code = ?, thumbnail = ?
		WHERE id = ?
	`

	_, err := r.db.Exec(query,
		product.Title, product.Description, product.CategoryID, product.Price,
		product.DiscountPercentage, product.Rating, product.Stock, product.Brand,
		product.SKU, product.Weight, product.Width, product.Height, product.Depth,
		product.WarrantyInformation, product.ShippingInformation,
		product.AvailabilityStatus, product.ReturnPolicy,
		product.MinimumOrderQuantity, product.UpdatedAt, product.Barcode, product.QRCode,
		product.Thumbnail, product.ID,
	)

	if err != nil {
		r.logger.Error("Failed to update product", err)
		return err
	}

	return nil
}

func (r *ProductRepository) DeleteProduct(id int) error {
	// Delete related data first (foreign key constraints)
	if err := r.DeleteProductImages(id); err != nil {
		return err
	}
	// if err := r.DeleteProductReviews(id); err != nil {
	// 	return err
	// }

	// Delete product_tags
	// _, err := r.db.Exec("DELETE FROM ilyes_product_tags WHERE product_id = ?", id)
	// if err != nil {
	// 	r.logger.Error("Failed to delete product tags", err)
	// 	return err
	// }

	// Delete product
	result, err := r.db.Exec("DELETE FROM ilyes_products WHERE id = ?", id)
	if err != nil {
		r.logger.Error("Failed to delete product", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		r.logger.Error("Failed to get rows affected", err)
		return err
	}

	if rowsAffected == 0 {
		return ErrProductNotFound
	}

	return nil
}

func (r *ProductRepository) ProductExists(id int) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM ilyes_products WHERE id = ?)"
	err := r.db.QueryRow(query, id).Scan(&exists)
	if err != nil {
		r.logger.Error("Failed to check if product exists", err)
		return false, err
	}
	return exists, nil
}

// ============================================================================
// Product queries
// ============================================================================

func (r *ProductRepository) SearchProducts(name string, order string, categoryID *int, limit, offset int) ([]models.Product, error) {
	orderBy := "rating DESC"
	switch order {
	case "price_asc":
		orderBy = "price ASC"
	case "price_desc":
		orderBy = "price DESC"
	case "name":
		orderBy = "title ASC"
	case "rating":
		orderBy = "rating DESC"
	}

	query := `
		SELECT id, title, description, category_id, price, discount_percentage,
		       rating, stock, brand, sku, weight, width, height, depth,
		       warranty_information, shipping_information, availability_status,
		       return_policy, minimum_order_quantity, created_at, updated_at,
		       barcode, qr_code, thumbnail
		FROM ilyes_products
	`

	args := []interface{}{}
	conditions := []string{}

	// Add name filter if provided
	if name != "" {
		conditions = append(conditions, "(title LIKE ? OR description LIKE ?)")
		args = append(args, "%"+name+"%", "%"+name+"%")
	}

	// Add category filter if provided
	if categoryID != nil {
		conditions = append(conditions, "category_id = ?")
		args = append(args, *categoryID)
	}

	// Build WHERE clause if there are any conditions
	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}

	query += " ORDER BY " + orderBy

	// Add pagination
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)

		if offset > 0 {
			query += " OFFSET ?"
			args = append(args, offset)
		}
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		r.logger.Error("Failed to search products", err)
		return nil, err
	}
	defer rows.Close()

	return r.scanProducts(rows)
}

func (r *ProductRepository) GetProductsPaginated(limit, offset int, categoryID *int) ([]models.Product, int, error) {
	// Get total count
	countQuery := "SELECT COUNT(*) FROM ilyes_products"
	args := []interface{}{}

	if categoryID != nil {
		countQuery += " WHERE category_id = ?"
		args = append(args, *categoryID)
	}

	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		r.logger.Error("Failed to get product count", err)
		return nil, 0, err
	}

	// Get products
	query := `
		SELECT id, title, description, category_id, price, discount_percentage,
		       rating, stock, brand, sku, weight, width, height, depth,
		       warranty_information, shipping_information, availability_status,
		       return_policy, minimum_order_quantity, created_at, updated_at,
		       barcode, qr_code, thumbnail
		FROM ilyes_products
	`

	queryArgs := []interface{}{}
	if categoryID != nil {
		query += " WHERE category_id = ?"
		queryArgs = append(queryArgs, *categoryID)
	}

	query += " ORDER BY id LIMIT ? OFFSET ?"
	queryArgs = append(queryArgs, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		r.logger.Error("Failed to get paginated products", err)
		return nil, 0, err
	}
	defer rows.Close()

	products, err := r.scanProducts(rows)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *ProductRepository) GetProducts(limit, offset int) ([]models.Product, error) {
	query := `
		SELECT id, title, description, category_id, price, discount_percentage,
		       rating, stock, brand, sku, weight, width, height, depth,
		       warranty_information, shipping_information, availability_status,
		       return_policy, minimum_order_quantity, created_at, updated_at,
		       barcode, qr_code, thumbnail
		FROM ilyes_products
		ORDER BY id
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		r.logger.Error("Failed to get products", err)
		return nil, err
	}
	defer rows.Close()

	return r.scanProducts(rows)
}

// ============================================================================
// Category operations
// ============================================================================

func (r *ProductRepository) GetAllCategories() ([]models.Category, error) {
	query := "SELECT id, slug, name, url FROM ilyes_categories ORDER BY name"
	rows, err := r.db.Query(query)
	if err != nil {
		r.logger.Error("Failed to query all categories", err)
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.URL); err != nil {
			r.logger.Error("Failed to scan category row", err)
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func (r *ProductRepository) GetCategoryByID(id int) (*models.Category, error) {
	query := "SELECT id, slug, name, url FROM ilyes_categories WHERE id = ?"

	var c models.Category
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.Slug, &c.Name, &c.URL)

	if err == sql.ErrNoRows {
		r.logger.Error("Category not found", ErrCategoryNotFound)
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		r.logger.Error("Failed to query category by ID", err)
		return nil, err
	}

	return &c, nil
}

func (r *ProductRepository) GetCategoryBySlug(slug string) (*models.Category, error) {
	query := "SELECT id, slug, name, url FROM ilyes_categories WHERE slug = ?"

	var c models.Category
	err := r.db.QueryRow(query, slug).Scan(&c.ID, &c.Slug, &c.Name, &c.URL)

	if err == sql.ErrNoRows {
		r.logger.Error("Category not found", ErrCategoryNotFound)
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		r.logger.Error("Failed to query category by slug", err)
		return nil, err
	}

	return &c, nil
}

func (r *ProductRepository) CreateCategory(category *models.Category) error {
	query := "INSERT INTO ilyes_categories (slug, name, url) VALUES (?, ?, ?)"

	result, err := r.db.Exec(query, category.Slug, category.Name, category.URL)
	if err != nil {
		r.logger.Error("Failed to create category", err)
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		r.logger.Error("Failed to get last insert ID", err)
		return err
	}

	category.ID = int(id)
	return nil
}

// ============================================================================
// Product Image operations
// ============================================================================

func (r *ProductRepository) GetImagesByProductID(productID int) ([]models.ProductImage, error) {
	query := "SELECT id, product_id, image_url FROM ilyes_product_images WHERE product_id = ?"

	rows, err := r.db.Query(query, productID)
	if err != nil {
		r.logger.Error("Failed to query images for product", err)
		return nil, err
	}
	defer rows.Close()

	var images []models.ProductImage
	for rows.Next() {
		var img models.ProductImage
		if err := rows.Scan(&img.ID, &img.ProductID, &img.ImageURL); err != nil {
			r.logger.Error("Failed to scan image row", err)
			return nil, err
		}
		images = append(images, img)
	}

	return images, nil
}

func (r *ProductRepository) CreateProductImage(image *models.ProductImage) error {
	result, err := r.db.Exec(
		"INSERT INTO ilyes_product_images (product_id, image_url) VALUES (?, ?)",
		image.ProductID, image.ImageURL,
	)
	if err != nil {
		r.logger.Error("Failed to create product image", err)
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		r.logger.Error("Failed to get last insert ID", err)
		return err
	}

	image.ID = int(id)
	return nil
}

func (r *ProductRepository) DeleteProductImages(productID int) error {
	_, err := r.db.Exec("DELETE FROM ilyes_product_images WHERE product_id = ?", productID)
	if err != nil {
		r.logger.Error("Failed to delete product images", err)
		return err
	}
	return nil
}

func (r *ProductRepository) SyncProductImages(productID int, imageURLs []string) error {
	// Get existing images
	existingImages, err := r.GetImagesByProductID(productID)
	if err != nil {
		return err
	}

	// Create a map of existing image URLs for quick lookup
	existingURLMap := make(map[string]int) // URL -> ID
	for _, img := range existingImages {
		if img.ImageURL != nil {
			existingURLMap[*img.ImageURL] = img.ID
		}
	}

	// Create a map of new image URLs
	newURLMap := make(map[string]bool)
	for _, url := range imageURLs {
		newURLMap[url] = true
	}

	// Delete images that are no longer in the new list
	for url, imageID := range existingURLMap {
		if !newURLMap[url] {
			_, err := r.db.Exec("DELETE FROM ilyes_product_images WHERE id = ?", imageID)
			if err != nil {
				r.logger.Error("Failed to delete product image", err)
				return err
			}
		}
	}

	// Add new images that don't exist yet
	for _, url := range imageURLs {
		if _, exists := existingURLMap[url]; !exists {
			image := &models.ProductImage{
				ProductID: productID,
				ImageURL:  &url,
			}
			if err := r.CreateProductImage(image); err != nil {
				return err
			}
		}
	}

	return nil
}

// ============================================================================
// Tag operations
// ============================================================================

// func (r *ProductRepository) GetOrCreateTag(name string) (*models.Tag, error) {
// 	// Try to get existing tag
// 	var tag models.Tag
// 	query := "SELECT id, name FROM ilyes_tags WHERE name = ?"
// 	err := r.db.QueryRow(query, name).Scan(&tag.ID, &tag.Name)

// 	if err == nil {
// 		return &tag, nil
// 	}

// 	if err != sql.ErrNoRows {
// 		r.logger.Error("Failed to query tag by name", err)
// 		return nil, err
// 	}

// 	// Create new tag
// 	result, err := r.db.Exec("INSERT INTO ilyes_tags (name) VALUES (?)", name)
// 	if err != nil {
// 		r.logger.Error("Failed to create tag", err)
// 		return nil, err
// 	}

// 	id, err := result.LastInsertId()
// 	if err != nil {
// 		r.logger.Error("Failed to get last insert ID", err)
// 		return nil, err
// 	}

// 	tag.ID = int(id)
// 	tag.Name = name
// 	return &tag, nil
// }

// func (r *ProductRepository) GetTagByID(id int) (*models.Tag, error) {
// 	query := "SELECT id, name FROM ilyes_tags WHERE id = ?"

// 	var tag models.Tag
// 	err := r.db.QueryRow(query, id).Scan(&tag.ID, &tag.Name)

// 	if err == sql.ErrNoRows {
// 		r.logger.Error("Tag not found", ErrTagNotFound)
// 		return nil, ErrTagNotFound
// 	}
// 	if err != nil {
// 		r.logger.Error("Failed to query tag by ID", err)
// 		return nil, err
// 	}

// 	return &tag, nil
// }

// func (r *ProductRepository) GetTagsByProductID(productID int) ([]models.Tag, error) {
// 	query := `
// 		SELECT t.id, t.name
// 		FROM ilyes_tags t
// 		JOIN ilyes_product_tags pt ON t.id = pt.tag_id
// 		WHERE pt.product_id = ?
// 	`

// 	rows, err := r.db.Query(query, productID)
// 	if err != nil {
// 		r.logger.Error("Failed to query tags for product", err)
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var tags []models.Tag
// 	for rows.Next() {
// 		var tag models.Tag
// 		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
// 			r.logger.Error("Failed to scan tag row", err)
// 			return nil, err
// 		}
// 		tags = append(tags, tag)
// 	}

// 	return tags, nil
// }

// func (r *ProductRepository) SyncProductTags(productID int, tagNames []string) error {
// 	// Delete existing tags
// 	_, err := r.db.Exec("DELETE FROM ilyes_product_tags WHERE product_id = ?", productID)
// 	if err != nil {
// 		r.logger.Error("Failed to delete existing product tags", err)
// 		return err
// 	}

// 	// Add new tags
// 	for _, tagName := range tagNames {
// 		tag, err := r.GetOrCreateTag(tagName)
// 		if err != nil {
// 			return err
// 		}

// 		_, err = r.db.Exec(
// 			"INSERT INTO ilyes_product_tags (product_id, tag_id) VALUES (?, ?)",
// 			productID, tag.ID,
// 		)
// 		if err != nil {
// 			r.logger.Error("Failed to insert product tag", err)
// 			return err
// 		}
// 	}

// 	return nil
// }

// ============================================================================
// Product Review operations
// ============================================================================

// func (r *ProductRepository) GetReviewsByProductID(productID int) ([]models.ProductReview, error) {
// 	query := `
// 		SELECT id, product_id, rating, comment, review_date, reviewer_name, reviewer_email
// 		FROM ilyes_product_reviews
// 		WHERE product_id = ?
// 	`

// 	rows, err := r.db.Query(query, productID)
// 	if err != nil {
// 		r.logger.Error("Failed to query reviews for product", err)
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var reviews []models.ProductReview
// 	for rows.Next() {
// 		var review models.ProductReview
// 		if err := rows.Scan(
// 			&review.ID, &review.ProductID, &review.Rating, &review.Comment,
// 			&review.ReviewDate, &review.ReviewerName, &review.ReviewerEmail,
// 		); err != nil {
// 			r.logger.Error("Failed to scan review row", err)
// 			return nil, err
// 		}
// 		reviews = append(reviews, review)
// 	}

// 	return reviews, nil
// }

// func (r *ProductRepository) CreateProductReview(review *models.ProductReview) error {
// 	result, err := r.db.Exec(`
// 		INSERT INTO ilyes_product_reviews
// 		(product_id, rating, comment, review_date, reviewer_name, reviewer_email)
// 		VALUES (?, ?, ?, ?, ?, ?)`,
// 		review.ProductID, review.Rating, review.Comment, review.ReviewDate,
// 		review.ReviewerName, review.ReviewerEmail,
// 	)
// 	if err != nil {
// 		r.logger.Error("Failed to create product review", err)
// 		return err
// 	}

// 	id, err := result.LastInsertId()
// 	if err != nil {
// 		r.logger.Error("Failed to get last insert ID", err)
// 		return err
// 	}

// 	review.ID = int(id)
// 	return nil
// }

// func (r *ProductRepository) DeleteProductReviews(productID int) error {
// 	_, err := r.db.Exec("DELETE FROM ilyes_product_reviews WHERE product_id = ?", productID)
// 	if err != nil {
// 		r.logger.Error("Failed to delete product reviews", err)
// 		return err
// 	}
// 	return nil
// }

// func (r *ProductRepository) SyncProductReviews(productID int, reviews []models.ProductReview) error {
// 	// Delete existing reviews
// 	if err := r.DeleteProductReviews(productID); err != nil {
// 		return err
// 	}

// 	// Add new reviews
// 	for _, review := range reviews {
// 		review.ProductID = productID
// 		if err := r.CreateProductReview(&review); err != nil {
// 			return err
// 		}
// 	}

// 	return nil
// }

// ============================================================================
// Helper functions
// ============================================================================

func (r *ProductRepository) scanProducts(rows *sql.Rows) ([]models.Product, error) {
	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Description, &p.CategoryID, &p.Price, &p.DiscountPercentage,
			&p.Rating, &p.Stock, &p.Brand, &p.SKU, &p.Weight, &p.Width, &p.Height, &p.Depth,
			&p.WarrantyInformation, &p.ShippingInformation, &p.AvailabilityStatus,
			&p.ReturnPolicy, &p.MinimumOrderQuantity, &p.CreatedAt, &p.UpdatedAt,
			&p.Barcode, &p.QRCode, &p.Thumbnail,
		); err != nil {
			r.logger.Error("Failed to scan product row", err)
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) fetchProductRelations(p *models.Product) error {
	// Fetch category
	if p.CategoryID != nil {
		category, err := r.GetCategoryByID(*p.CategoryID)
		if err != nil && err != ErrCategoryNotFound {
			return err
		}
		p.Category = category
	}

	// Fetch images
	images, err := r.GetImagesByProductID(p.ID)
	if err != nil {
		return err
	}
	p.Images = images

	// // Fetch tags
	// tags, err := r.GetTagsByProductID(p.ID)
	// if err != nil {
	// 	return err
	// }
	// p.Tags = tags

	// // Fetch reviews
	// reviews, err := r.GetReviewsByProductID(p.ID)
	// if err != nil {
	// 	return err
	// }
	// p.Reviews = reviews

	return nil
}
