package models

import "time"

// ProductReview represents a customer review for a product
// in the ilyes_product_reviews table.
type ProductReview struct {
	ID            int        `json:"id" db:"id"`
	ProductID     int        `json:"product_id" db:"product_id"`
	Rating        *int       `json:"rating,omitempty" db:"rating"`
	Comment       *string    `json:"comment,omitempty" db:"comment"`
	ReviewDate    *time.Time `json:"review_date,omitempty" db:"review_date"`
	ReviewerName  *string    `json:"reviewer_name,omitempty" db:"reviewer_name"`
	ReviewerEmail *string    `json:"reviewer_email,omitempty" db:"reviewer_email"`
}
