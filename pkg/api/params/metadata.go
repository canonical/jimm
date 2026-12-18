// Copyright 2026 Canonical.

package params

// EntityMetadataTarget identifies a model or an application within a model.
// ModelTag is required for application targets. For model targets it is
// optional and, if supplied, must match EntityTag.
type EntityMetadataTarget struct {
	EntityTag string `json:"entity-tag"`
	ModelTag  string `json:"model-tag,omitempty"`
}

// GetMetadataRequest identifies the entity whose metadata should be read.
type GetMetadataRequest struct {
	Entity EntityMetadataTarget `json:"entity"`
}

// SetMetadataRequest sets the supplied fields without changing other metadata.
// Values are lists because a field may allow more than one value.
type SetMetadataRequest struct {
	Entity   EntityMetadataTarget `json:"entity"`
	Metadata map[string]any       `json:"metadata"`
}

// RemoveMetadataRequest deletes all metadata or the specified fields, but not both.
type RemoveMetadataRequest struct {
	Entity EntityMetadataTarget `json:"entity"`
	All    bool                 `json:"all"`
	Fields []string             `json:"fields,omitempty"`
}

// QueryMetadataRequest finds entities matching the supplied metadata filters.
// An empty filter list lists every entity the caller can read.
type QueryMetadataRequest struct {
	Filters []MetadataFilter `json:"filters"`
}

// MetadataFilter matches one field and value. Values are compared as JSON;
// an array value matches entities whose value contains it.
type MetadataFilter struct {
	Field string `json:"field"`
	Value any    `json:"value"`
}

// MetadataResults contains the metadata of a single entity, keyed by field.
// A field that allows multiple values has a JSON array as its value.
type MetadataResults struct {
	Metadata map[string]any `json:"metadata"`
}

// MetadataSchema describes one field of an entity type.
type MetadataSchemaField struct {
	DisplayName string   `json:"display-name"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Limit       int      `json:"limit"`
	Format      string   `json:"format,omitempty"`
	Minimum     *float64 `json:"minimum,omitempty"`
	Maximum     *float64 `json:"maximum,omitempty"`
	MaxLength   int      `json:"max-length,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
}

// MetadataSchema describes the fields an entity type accepts.
type MetadataSchema struct {
	EntityType string                `json:"entity-type"`
	Fields     []MetadataSchemaField `json:"fields"`
}

// GetSchemaResponse returns the schema for every entity type.
type GetSchemaResponse struct {
	Schemas []MetadataSchema `json:"schemas"`
}

// MetadataMatch identifies an entity whose metadata matched a filter.
type MetadataMatch struct {
	Entity EntityMetadataTarget `json:"entity"`
}

// QueryMetadataResponse lists the entities visible to the caller that matched.
type QueryMetadataResponse struct {
	Results []MetadataMatch `json:"results"`
}
