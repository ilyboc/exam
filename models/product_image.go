package models

// ProductImage represents an image associated with a product
// in the ilyes_product_images table.
type ProductImage struct {
	ID        int     `json:"id" db:"id"`
	ProductID int     `json:"product_id" db:"product_id"`
	ImageURL  *string `json:"image_url,omitempty" db:"image_url"`
}
