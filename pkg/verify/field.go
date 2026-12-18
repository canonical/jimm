// Copyright 2026 Canonical.

package verify

import "encoding/json"

// Type is the JSON type a field's values must have.
type Type string

const (
	TypeString Type = "string"
	TypeNumber Type = "number"
)

// Field describes one assigned field. Nil bounds and empty allowed values mean
// no restriction. Limit is at least one.
type Field struct {
	Name          string
	Description   string
	Type          Type
	Limit         int
	Format        string
	Minimum       *float64
	Maximum       *float64
	MaxLength     int
	AllowedValues json.RawMessage
	Pattern       string
}
