// Copyright 2026 Canonical.

// Package metadata manages user-defined metadata on models and applications,
// enforcing the OpenFGA relations the caller has on the entity's model.
package metadata

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/juju/names/v6"

	"github.com/canonical/jimm/v3/internal/db"
	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/openfga"
	ofganames "github.com/canonical/jimm/v3/internal/openfga/names"
	apiparams "github.com/canonical/jimm/v3/pkg/api/params"
)

// Manager manages metadata for models and applications.
type Manager struct {
	store *db.Database
}

// NewManager creates a metadata manager backed by store.
func NewManager(store *db.Database) *Manager {
	return &Manager{store: store}
}

// EntityTarget identifies a model or an application within a model. Type
// selects which; Model is always set, Application only for applications.
type EntityTarget struct {
	Type        dbmodel.EntityType
	Model       db.ModelTarget
	Application names.ApplicationTag // zero for models
}

// GetMetadata returns the metadata of the target. The caller must have reader
// access to the target's model.
func (m *Manager) GetMetadata(ctx context.Context, user *openfga.User, target EntityTarget) (map[string]any, error) {
	if err := m.requireModelAccess(ctx, user, target, ofganames.ReaderRelation); err != nil {
		return nil, err
	}
	var values []dbmodel.Metadata
	var err error
	switch target.Type {
	case dbmodel.EntityTypeModel:
		values, err = m.store.ListModelMetadata(ctx, target.Model)
	case dbmodel.EntityTypeApplication:
		values, err = m.store.ListApplicationMetadata(ctx, db.ApplicationTarget{Model: target.Model, Application: target.Application})
	default:
		return nil, errors.Codef(errors.CodeBadRequest, "unsupported metadata entity type %q", target.Type)
	}
	if err != nil {
		return nil, err
	}
	result := make(map[string]any, len(values))
	for _, value := range values {
		var decoded any
		if err := json.Unmarshal(value.Value, &decoded); err != nil {
			return nil, errors.Codef(errors.CodeServerConfiguration, "invalid metadata value for %q: %w", value.Field, err)
		}
		result[value.Field] = decoded
	}
	return result, nil
}

// SetMetadata validates and stores the supplied fields on the target, leaving
// other fields unchanged. The caller must have writer access to the target's
// model.
func (m *Manager) SetMetadata(ctx context.Context, user *openfga.User, target EntityTarget, values map[string]any) error {
	if err := m.requireModelAccess(ctx, user, target, ofganames.WriterRelation); err != nil {
		return err
	}
	for field, value := range values {
		var err error
		switch target.Type {
		case dbmodel.EntityTypeModel:
			err = m.store.SetModelMetadata(ctx, target.Model, field, value)
		case dbmodel.EntityTypeApplication:
			err = m.store.SetApplicationMetadata(ctx, db.ApplicationTarget{Model: target.Model, Application: target.Application}, field, value)
		default:
			return errors.Codef(errors.CodeBadRequest, "unsupported metadata entity type %q", target.Type)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// RemoveMetadata deletes the given fields from the target, or every field if
// all is true. The caller must have writer access to the target's model.
func (m *Manager) RemoveMetadata(ctx context.Context, user *openfga.User, target EntityTarget, fields []string, all bool) error {
	if err := m.requireModelAccess(ctx, user, target, ofganames.WriterRelation); err != nil {
		return err
	}
	switch target.Type {
	case dbmodel.EntityTypeModel:
		return m.store.RemoveModelMetadata(ctx, target.Model, fields, all)
	case dbmodel.EntityTypeApplication:
		return m.store.RemoveApplicationMetadata(ctx, db.ApplicationTarget{Model: target.Model, Application: target.Application}, fields, all)
	default:
		return errors.Codef(errors.CodeBadRequest, "unsupported metadata entity type %q", target.Type)
	}
}

// GetSchema returns the schema for every entity type, so clients can render
// and validate fields without hardcoding them.
func (m *Manager) GetSchema(ctx context.Context) (apiparams.GetSchemaResponse, error) {
	response := apiparams.GetSchemaResponse{}
	for _, entityType := range []dbmodel.EntityType{dbmodel.EntityTypeModel, dbmodel.EntityTypeApplication} {
		document, err := m.store.GetMetadataSchema(ctx, entityType)
		if err != nil {
			return apiparams.GetSchemaResponse{}, err
		}
		schema, err := schemaFromDocument(entityType, document)
		if err != nil {
			return apiparams.GetSchemaResponse{}, err
		}
		response.Schemas = append(response.Schemas, schema)
	}
	return response, nil
}

// QueryMetadata returns the models and applications that have metadata matching
// any filter, restricted to models the caller can read. An empty filter list
// returns every entity with metadata in the caller's readable models.
func (m *Manager) QueryMetadata(ctx context.Context, user *openfga.User, filters []apiparams.MetadataFilter) ([]apiparams.MetadataMatch, error) {
	if user == nil {
		return nil, errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}
	modelUUIDs, err := user.ListModels(ctx, ofganames.ReaderRelation)
	if err != nil {
		return nil, err
	}
	dbFilters := make([]db.MetadataFilter, 0, len(filters))
	for _, filter := range filters {
		dbFilters = append(dbFilters, db.MetadataFilter{Field: filter.Field, Value: filter.Value})
	}

	var matches []apiparams.MetadataMatch
	models, err := m.store.QueryModelsByMetadata(ctx, modelUUIDs, dbFilters)
	if err != nil {
		return nil, err
	}
	for _, id := range models {
		matches = append(matches, apiparams.MetadataMatch{Entity: apiparams.EntityMetadataTarget{EntityTag: names.NewModelTag(id).String()}})
	}
	applications, err := m.store.QueryApplicationsByMetadata(ctx, modelUUIDs, dbFilters)
	if err != nil {
		return nil, err
	}
	for _, application := range applications {
		matches = append(matches, apiparams.MetadataMatch{Entity: apiparams.EntityMetadataTarget{
			EntityTag: names.NewApplicationTag(application.Name).String(),
			ModelTag:  names.NewModelTag(application.ModelUUID).String(),
		}})
	}
	return matches, nil
}

// requireModelAccess checks that the user has the relation on the target's model.
func (m *Manager) requireModelAccess(ctx context.Context, user *openfga.User, target EntityTarget, relation openfga.Relation) error {
	if user == nil {
		return errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}
	allowed, err := user.HasModelRelation(ctx, names.NewModelTag(target.Model.UUID.String()), relation)
	if err != nil {
		return err
	}
	if !allowed {
		return errors.Codef(errors.CodeUnauthorized, "unauthorized")
	}
	return nil
}

// schemaProperty is one property of a rendered JSON Schema document.
type schemaProperty struct {
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Format      string          `json:"format"`
	Minimum     *float64        `json:"minimum"`
	Maximum     *float64        `json:"maximum"`
	MaxLength   int             `json:"maxLength"`
	Enum        []string        `json:"enum"`
	Pattern     string          `json:"pattern"`
	MaxItems    int             `json:"maxItems"`
	Items       *schemaProperty `json:"items"`
}

// schemaFromDocument converts a rendered JSON Schema into the API's field list.
func schemaFromDocument(entityType dbmodel.EntityType, document json.RawMessage) (apiparams.MetadataSchema, error) {
	var parsed struct {
		Properties map[string]schemaProperty `json:"properties"`
	}
	if err := json.Unmarshal(document, &parsed); err != nil {
		return apiparams.MetadataSchema{}, errors.Codef(errors.CodeServerConfiguration, "invalid metadata schema: %w", err)
	}
	schema := apiparams.MetadataSchema{EntityType: string(entityType)}
	for name, property := range parsed.Properties {
		field := apiparams.MetadataSchemaField{
			DisplayName: name,
			Description: property.Description,
			Type:        property.Type,
			Limit:       1,
			Format:      property.Format,
			Minimum:     property.Minimum,
			Maximum:     property.Maximum,
			MaxLength:   property.MaxLength,
			Enum:        property.Enum,
			Pattern:     property.Pattern,
		}
		// A multi-value field is an array whose items carry the value schema.
		if property.Type == "array" && property.Items != nil {
			field.Limit = property.MaxItems
			item := *property.Items
			field.Description, field.Type = item.Description, item.Type
			field.Format, field.Minimum, field.Maximum = item.Format, item.Minimum, item.Maximum
			field.MaxLength, field.Enum, field.Pattern = item.MaxLength, item.Enum, item.Pattern
		}
		schema.Fields = append(schema.Fields, field)
	}
	sort.Slice(schema.Fields, func(i, j int) bool { return schema.Fields[i].DisplayName < schema.Fields[j].DisplayName })
	return schema, nil
}
