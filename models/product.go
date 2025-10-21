package models

import "time"

// Product represents a product in the ilyes_products table.
type Product struct {
	ID                    int       `json:"id" db:"id"`
	Title                 string    `json:"title" db:"title"`
	Description           *string   `json:"description,omitempty" db:"description"`
	CategoryID            *int      `json:"category_id,omitempty" db:"category_id"`
	Price                 *float64  `json:"price,omitempty" db:"price"`
	DiscountPercentage    *float64  `json:"discount_percentage,omitempty" db:"discount_percentage"`
	Rating                *float64  `json:"rating,omitempty" db:"rating"`
	Stock                 *int      `json:"stock,omitempty" db:"stock"`
	Brand                 *string   `json:"brand,omitempty" db:"brand"`
	SKU                   *string   `json:"sku,omitempty" db:"sku"`
	Weight                *float64  `json:"weight,omitempty" db:"weight"`
	Width                 *float64  `json:"width,omitempty" db:"width"`
	Height                *float64  `json:"height,omitempty" db:"height"`
	Depth                 *float64  `json:"depth,omitempty" db:"depth"`
	WarrantyInformation   *string   `json:"warranty_information,omitempty" db:"warranty_information"`
	ShippingInformation   *string   `json:"shipping_information,omitempty" db:"shipping_information"`
	AvailabilityStatus    *string   `json:"availability_status,omitempty" db:"availability_status"`
	ReturnPolicy          *string   `json:"return_policy,omitempty" db:"return_policy"`
	MinimumOrderQuantity  *int      `json:"minimum_order_quantity,omitempty" db:"minimum_order_quantity"`
	CreatedAt             *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt             *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	Barcode               *string   `json:"barcode,omitempty" db:"barcode"`
	QRCode                *string   `json:"qr_code,omitempty" db:"qr_code"`
	Thumbnail             *string   `json:"thumbnail,omitempty" db:"thumbnail"`

	// Relationships (not in database, populated via joins)
	Category              *Category       `json:"category,omitempty" db:"-"`
	Tags                  []Tag           `json:"tags,omitempty" db:"-"`
	Images                []ProductImage  `json:"images,omitempty" db:"-"`
	Reviews               []ProductReview `json:"reviews,omitempty" db:"-"`
}
