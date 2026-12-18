// Copyright 2026 Canonical.

// Package verify compiles and validates standard JSON Schema documents.
// It has no database dependencies and can be used by servers and clients.
package verify

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Document builds a draft 2020-12 JSON Schema from field definitions.
// Unassigned properties are rejected; limits above one produce arrays.
func Document(fields []Field) (json.RawMessage, error) {
	properties := make(map[string]any, len(fields))
	for _, field := range fields {
		if field.Limit < 1 {
			return nil, fmt.Errorf("field %q limit must be at least one", field.Name)
		}
		if _, exists := properties[field.Name]; exists {
			return nil, fmt.Errorf("duplicate field %q", field.Name)
		}

		value := map[string]any{"type": field.Type}
		if field.Description != "" {
			value["description"] = field.Description
		}
		if field.Format != "" {
			value["format"] = field.Format
		}
		if field.Minimum != nil {
			value["minimum"] = *field.Minimum
		}
		if field.Maximum != nil {
			value["maximum"] = *field.Maximum
		}
		if field.MaxLength > 0 {
			value["maxLength"] = field.MaxLength
		}
		if len(field.AllowedValues) > 0 {
			value["enum"] = field.AllowedValues
		}
		if field.Pattern != "" {
			value["pattern"] = field.Pattern
		}
		if field.Limit > 1 {
			value = map[string]any{"type": "array", "maxItems": field.Limit, "items": value}
		}
		properties[field.Name] = value
	}

	document, err := json.Marshal(map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"additionalProperties": false,
		"properties":           properties,
	})
	if err != nil {
		return nil, fmt.Errorf("encoding schema: %w", err)
	}
	return document, nil
}

// Compile compiles a JSON Schema document with format assertions enabled.
func Compile(document []byte) (*jsonschema.Schema, error) {
	decoded, err := jsonschema.UnmarshalJSON(bytes.NewReader(document))
	if err != nil {
		return nil, fmt.Errorf("decoding schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	// The compiler needs an absolute URI to register the in-memory schema under.
	// A new compiler is created per call, so this never collides.
	const resource = "urn:jimm:metadata"
	if err := compiler.AddResource(resource, decoded); err != nil {
		return nil, fmt.Errorf("loading schema: %w", err)
	}
	schema, err := compiler.Compile(resource)
	if err != nil {
		return nil, fmt.Errorf("compiling schema: %w", err)
	}
	return schema, nil
}

// Validate checks a JSON-compatible Go value against a compiled schema.
// Values retain their JSON types; numeric strings are not coerced to numbers.
func Validate(schema *jsonschema.Schema, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encoding value: %w", err)
	}
	decoded, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("decoding value: %w", err)
	}
	return schema.Validate(decoded)
}
