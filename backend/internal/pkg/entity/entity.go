// Package entity holds small cross-module data types shared through
// internal/pkg (00_AI_RULES.md §1). Nothing here carries business logic.
package entity

// TagRef is a user tag as attached to a file (files module listings embed
// these; the tags module owns the underlying tables).
type TagRef struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}
