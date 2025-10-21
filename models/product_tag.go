package models

// ProductTag represents the many-to-many relationship between products and tags
// in the ilyes_products_tags table.
type ProductTag struct {
	ProductID int `json:"product_id" db:"product_id"`
	TagID     int `json:"tag_id" db:"tag_id"`
}
