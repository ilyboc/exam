package models

// Category represents a product category in the ilyes_categories table.
type Category struct {
	ID   int     `json:"id" db:"id"`
	Slug string  `json:"slug" db:"slug"`
	Name string  `json:"name" db:"name"`
	URL  *string `json:"url,omitempty" db:"url"`
}
