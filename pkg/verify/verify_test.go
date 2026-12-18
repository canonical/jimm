// Copyright 2026 Canonical.

package verify_test

import (
	"encoding/json"
	"testing"

	qt "github.com/frankban/quicktest"

	"github.com/canonical/jimm/v3/pkg/verify"
)

func TestDocument(t *testing.T) {
	c := qt.New(t)
	zero, hundred := 0.0, 100.0
	document, err := verify.Document([]verify.Field{
		{Name: "Owner", Type: verify.TypeString, Limit: 1, Format: "email", MaxLength: 200},
		{Name: "SLA", Type: verify.TypeNumber, Limit: 1, Minimum: &zero, Maximum: &hundred},
		{Name: "Codes", Type: verify.TypeString, Description: "Allowed codes", Limit: 2,
			Pattern: "^([A-Z]{2})$", AllowedValues: json.RawMessage(`["AB","CD"]`)},
	})
	c.Assert(err, qt.IsNil)
	c.Check(string(document), qt.JSONEquals, map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"Owner": map[string]any{"type": "string", "format": "email", "maxLength": 200},
			"SLA":   map[string]any{"type": "number", "minimum": 0, "maximum": 100},
			"Codes": map[string]any{
				"type": "array", "maxItems": 2,
				"items": map[string]any{"type": "string", "description": "Allowed codes", "pattern": "^([A-Z]{2})$", "enum": []any{"AB", "CD"}},
			},
		},
	})

	schema, err := verify.Compile(document)
	c.Assert(err, qt.IsNil)
	c.Check(verify.Validate(schema, map[string]any{"Owner": "ops@example.org", "SLA": 50, "Codes": []string{"AB"}}), qt.IsNil)
}

func TestDocumentInvalid(t *testing.T) {
	c := qt.New(t)
	for _, fields := range [][]verify.Field{
		{{Name: "Owner", Type: verify.TypeString, Limit: 0}},
		{{Name: "Owner", Type: verify.TypeString, Limit: 1}, {Name: "Owner", Type: verify.TypeString, Limit: 1}},
		{{Name: "Codes", Type: verify.TypeString, Limit: 1, AllowedValues: json.RawMessage(`not json`)}},
	} {
		_, err := verify.Document(fields)
		c.Check(err, qt.Not(qt.IsNil))
	}
}
