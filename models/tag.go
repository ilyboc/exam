package models

// Tag represents a tag in the ilyes_tags table.
type Tag struct {
	ID   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}
