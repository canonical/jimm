// Copyright 2026 Canonical.

package params

// EntityMetadataTarget identifies a model or an application within a model.
// ModelTag is required for application targets. For model targets, it is
// optional and must match EntityTag if supplied.
type EntityMetadataTarget struct {
	EntityTag string `json:"entity-tag"`
	ModelTag  string `json:"model-tag,omitempty"`
}

// GetMetadataRequest identifies the entity whose metadata should be read.
type GetMetadataRequest struct {
	Entity EntityMetadataTarget `json:"entity"`
}

// SetMetadataRequest sets the supplied keys without changing other metadata.
type SetMetadataRequest struct {
	Entity   EntityMetadataTarget `json:"entity"`
	Metadata map[string]string    `json:"metadata"`
}

// RemoveMetadataRequest deletes all metadata or the specified keys, but not both.
type RemoveMetadataRequest struct {
	Entity EntityMetadataTarget `json:"entity"`
	All    bool                 `json:"all"`
	Keys   []string             `json:"keys,omitempty"`
}

// QueryMetadataRequest finds entities matching the supplied metadata filter.
type QueryMetadataRequest struct {
	Matcher *MetadataMatcher `json:"matcher"`
}

// MetadataMatcher matches an exact key/value pair. The key must not be empty.
type MetadataMatcher struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// MetadataResults contains all metadata for a single entity.
type MetadataResults struct {
	Metadata map[string]string `json:"metadata"`
}

// QueryMetadataResponse lists metadata matches visible to the caller.
type QueryMetadataResponse struct {
	Results []MetadataMatch `json:"results"`
}

// MetadataMatch identifies the entity and key/value pair that matched the filter.
type MetadataMatch struct {
	Entity EntityMetadataTarget `json:"entity"`
	Key    string               `json:"key"`
	Value  string               `json:"value"`
}
