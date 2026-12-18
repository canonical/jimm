// Copyright 2026 Canonical.

package db

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/juju/names/v6"
	"gorm.io/gorm/clause"

	"github.com/canonical/jimm/v3/internal/dbmodel"
	"github.com/canonical/jimm/v3/internal/errors"
	"github.com/canonical/jimm/v3/internal/servermon"
	"github.com/canonical/jimm/v3/pkg/verify"
)

// ModelTarget identifies a model for metadata operations.
type ModelTarget struct {
	UUID uuid.UUID
}

// ApplicationTarget identifies an application within its parent model.
// The caller must check application existence against the controller.
type ApplicationTarget struct {
	Model       ModelTarget
	Application names.ApplicationTag
}

// SetModelMetadata validates and replaces a JSON field value on a model.
func (d *Database) SetModelMetadata(ctx context.Context, target ModelTarget, field string, value any) error {
	return d.setMetadata(ctx, dbmodel.EntityTypeModel, target, "", field, value)
}

// SetApplicationMetadata validates and replaces a JSON field value on an application.
func (d *Database) SetApplicationMetadata(ctx context.Context, target ApplicationTarget, field string, value any) error {
	return d.setMetadata(ctx, dbmodel.EntityTypeApplication, target.Model, target.Application.Id(), field, value)
}

// ListModelMetadata lists the model's metadata ordered by field.
func (d *Database) ListModelMetadata(ctx context.Context, target ModelTarget) ([]dbmodel.Metadata, error) {
	return d.listMetadata(ctx, dbmodel.EntityTypeModel, target, "")
}

// ListApplicationMetadata lists the application's metadata ordered by field.
func (d *Database) ListApplicationMetadata(ctx context.Context, target ApplicationTarget) ([]dbmodel.Metadata, error) {
	return d.listMetadata(ctx, dbmodel.EntityTypeApplication, target.Model, target.Application.Id())
}

// RemoveModelMetadata removes the given field values from a model, or every
// value if all is true.
func (d *Database) RemoveModelMetadata(ctx context.Context, target ModelTarget, fields []string, all bool) error {
	return d.removeMetadata(ctx, dbmodel.EntityTypeModel, target, "", fields, all)
}

// RemoveApplicationMetadata removes the given field values from an
// application, or every value if all is true.
func (d *Database) RemoveApplicationMetadata(ctx context.Context, target ApplicationTarget, fields []string, all bool) error {
	return d.removeMetadata(ctx, dbmodel.EntityTypeApplication, target.Model, target.Application.Id(), fields, all)
}

func (d *Database) setMetadata(ctx context.Context, entityType dbmodel.EntityType, model ModelTarget, applicationName, field string, value any) (err error) {
	const op = "db.setMetadata"
	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	modelID, err := d.metadataModelID(ctx, entityType, model, applicationName)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return errors.Codef(errors.CodeBadRequest, "metadata value is not JSON: %w", err)
	}
	assignmentID, err := d.validateMetadata(ctx, entityType, field, raw)
	if err != nil {
		return err
	}

	metadata := dbmodel.Metadata{
		ModelID:         modelID,
		ApplicationName: applicationName,
		EntityType:      entityType,
		EntityFieldID:   assignmentID,
		Value:           dbmodel.JSON(raw),
	}
	if err := d.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "entity_type"},
			{Name: "model_id"},
			{Name: "application_name"},
			{Name: "entity_field_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"value"}),
	}).Create(&metadata).Error; err != nil {
		return dbError(err)
	}
	return nil
}

func (d *Database) listMetadata(ctx context.Context, entityType dbmodel.EntityType, model ModelTarget, applicationName string) (_ []dbmodel.Metadata, err error) {
	const op = "db.listMetadata"
	if err := d.ready(); err != nil {
		return nil, err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	modelID, err := d.metadataModelID(ctx, entityType, model, applicationName)
	if err != nil {
		return nil, err
	}

	var metadata []dbmodel.Metadata
	err = d.DB.WithContext(ctx).
		Select("metadata.*").
		Preload("EntityField.Field").
		Joins("JOIN inventory_entity_fields ON inventory_entity_fields.id = metadata.entity_field_id").
		Joins("JOIN inventory_fields ON inventory_fields.id = inventory_entity_fields.field_id").
		Where("entity_type = ? AND model_id = ? AND application_name = ?", entityType, modelID, applicationName).
		Order("inventory_fields.display_name").
		Find(&metadata).Error
	if err != nil {
		return nil, dbError(err)
	}
	for i := range metadata {
		metadata[i].Field = metadata[i].EntityField.Field.DisplayName
	}
	return metadata, nil
}

func (d *Database) removeMetadata(ctx context.Context, entityType dbmodel.EntityType, model ModelTarget, applicationName string, fields []string, all bool) (err error) {
	const op = "db.removeMetadata"
	if err := d.ready(); err != nil {
		return err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	modelID, err := d.metadataModelID(ctx, entityType, model, applicationName)
	if err != nil {
		return err
	}
	if !all && len(fields) == 0 {
		return errors.Codef(errors.CodeBadRequest, "no fields specified and all is false")
	}
	query := d.DB.WithContext(ctx).
		Where("entity_type = ? AND model_id = ? AND application_name = ?", entityType, modelID, applicationName)
	if !all {
		assignmentIDs := make([]uint, 0, len(fields))
		for _, field := range fields {
			assignment, err := d.metadataAssignmentID(ctx, entityType, field)
			if err != nil {
				if errors.ErrorCode(err) == errors.CodeNotFound {
					return errors.Codef(errors.CodeBadRequest, "metadata field %q is not assigned to %s", field, entityType)
				}
				return err
			}
			assignmentIDs = append(assignmentIDs, assignment.ID)
		}
		query = query.Where("entity_field_id IN ?", assignmentIDs)
	}

	result := query.Delete(&dbmodel.Metadata{})
	if result.Error != nil {
		return dbError(result.Error)
	}
	if result.RowsAffected == 0 {
		if all {
			return errors.Codef(errors.CodeNotFound, "no metadata found")
		}
		return errors.Codef(errors.CodeNotFound, "metadata fields %v not found", fields)
	}
	return nil
}

// metadataModelID resolves the target's model row, rejecting malformed targets
// with BadRequest before they reach the database.
func (d *Database) metadataModelID(ctx context.Context, entityType dbmodel.EntityType, model ModelTarget, applicationName string) (uint, error) {
	validApplication := entityType == dbmodel.EntityTypeModel || names.IsValidApplication(applicationName)
	if model.UUID == uuid.Nil || !validApplication {
		return 0, errors.Codef(errors.CodeBadRequest, "invalid model or application target")
	}
	var stored dbmodel.Model
	if err := d.DB.WithContext(ctx).Select("id").Where("uuid = ?", model.UUID.String()).First(&stored).Error; err != nil {
		return 0, dbError(err)
	}
	return stored.ID, nil
}

// metadataAssignmentID returns the assignment of field to an entity type.
func (d *Database) metadataAssignmentID(ctx context.Context, entityType dbmodel.EntityType, field string) (dbmodel.InventoryEntityField, error) {
	var assignment dbmodel.InventoryEntityField
	err := d.DB.WithContext(ctx).
		Preload("Field").
		Where("entity_type_id = (SELECT id FROM inventory_entity_types WHERE name = ?)", entityType).
		Where("field_id = (SELECT id FROM inventory_fields WHERE display_name = ?)", field).
		First(&assignment).Error
	if err != nil {
		return assignment, dbError(err)
	}
	return assignment, nil
}

// GetMetadataSchema returns the JSON Schema document describing the metadata
// fields assigned to an entity type. It is built from the inventory definition
// tables on every call, so SQL edits take effect without a restart.
func (d *Database) GetMetadataSchema(ctx context.Context, entityType dbmodel.EntityType) (json.RawMessage, error) {
	fields, _, err := d.metadataFields(ctx, entityType)
	if err != nil {
		return nil, err
	}
	return verify.Document(fields)
}

// metadataFields loads the fields assigned to an entity type, keyed by display name.
func (d *Database) metadataFields(ctx context.Context, entityType dbmodel.EntityType) ([]verify.Field, map[string]uint, error) {
	var assignments []dbmodel.InventoryEntityField
	err := d.DB.WithContext(ctx).
		Preload("Field.FieldType").
		Where("entity_type_id = (SELECT id FROM inventory_entity_types WHERE name = ?)", entityType).
		Find(&assignments).Error
	if err != nil {
		return nil, nil, dbError(err)
	}

	fields := make([]verify.Field, 0, len(assignments))
	assignmentIDs := make(map[string]uint, len(assignments))
	for _, assignment := range assignments {
		fieldType := assignment.Field.FieldType
		assignmentIDs[assignment.Field.DisplayName] = assignment.ID
		field := verify.Field{
			Name:          assignment.Field.DisplayName,
			Description:   assignment.Field.Purpose.String,
			Type:          verify.Type(fieldType.JSONType),
			Limit:         assignment.Limit,
			Format:        fieldType.Format.String,
			Minimum:       nullableFloat(fieldType.MinValue),
			Maximum:       nullableFloat(fieldType.MaxValue),
			MaxLength:     fieldType.MaxLength,
			AllowedValues: json.RawMessage(fieldType.AllowedValues),
		}
		if fieldType.ValidationExpr.Valid {
			field.Pattern = "^(" + fieldType.ValidationExpr.String + ")$"
		}
		fields = append(fields, field)
	}
	return fields, assignmentIDs, nil
}

// validateMetadata validates a field value against the entity type's schema,
// returning the assignment ID to store the value under.
func (d *Database) validateMetadata(ctx context.Context, entityType dbmodel.EntityType, field string, raw []byte) (uint, error) {
	fields, assignmentIDs, err := d.metadataFields(ctx, entityType)
	if err != nil {
		return 0, err
	}
	document, err := verify.Document(fields)
	if err != nil {
		return 0, err
	}
	schema, err := verify.Compile(document)
	if err != nil {
		return 0, err
	}
	if err := verify.Validate(schema, map[string]any{field: json.RawMessage(raw)}); err != nil {
		return 0, errors.Codef(errors.CodeBadRequest, "invalid metadata: %w", err)
	}
	assignmentID, ok := assignmentIDs[field]
	if !ok {
		return 0, errors.Codef(errors.CodeBadRequest, "metadata field %q is not assigned to %s", field, entityType)
	}
	return assignmentID, nil
}

func nullableFloat(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	value := v.Float64
	return &value
}

// MetadataFilter is one key=value pair to match. Values are compared as JSON.
type MetadataFilter struct {
	Field string
	Value any
}

// Application identifies an application within its parent model.
type Application struct {
	ModelUUID string
	Name      string
}

// QueryModelsByMetadata returns the UUIDs of the given models whose metadata
// matches any filter. An empty modelUUIDs matches nothing.
func (d *Database) QueryModelsByMetadata(ctx context.Context, modelUUIDs []string, filters []MetadataFilter) ([]string, error) {
	entities, err := d.queryMetadata(ctx, dbmodel.EntityTypeModel, modelUUIDs, filters)
	if err != nil {
		return nil, err
	}
	uuids := make([]string, 0, len(entities))
	for _, entity := range entities {
		uuids = append(uuids, entity.ModelUUID)
	}
	return uuids, nil
}

// QueryApplicationsByMetadata returns the applications in the given models
// whose metadata matches any filter. An empty modelUUIDs matches nothing.
func (d *Database) QueryApplicationsByMetadata(ctx context.Context, modelUUIDs []string, filters []MetadataFilter) ([]Application, error) {
	entities, err := d.queryMetadata(ctx, dbmodel.EntityTypeApplication, modelUUIDs, filters)
	if err != nil {
		return nil, err
	}
	applications := make([]Application, 0, len(entities))
	for _, entity := range entities {
		applications = append(applications, Application{ModelUUID: entity.ModelUUID, Name: entity.Application})
	}
	return applications, nil
}

// entity identifies a model or application that matched a metadata query.
// Application is empty for models.
type entity struct {
	ModelUUID   string
	Application string
}

// queryMetadata returns the distinct entities of the given type in the given
// models whose metadata matches any filter. With no filters it returns every
// entity of that type that has metadata; an empty modelUUIDs matches nothing.
func (d *Database) queryMetadata(ctx context.Context, entityType dbmodel.EntityType, modelUUIDs []string, filters []MetadataFilter) (_ []entity, err error) {
	const op = "db.queryMetadata"
	if err := d.ready(); err != nil {
		return nil, err
	}

	durationObserver := servermon.DurationObserver(servermon.DBQueryDurationHistogram, op)
	defer durationObserver()
	defer servermon.ErrorCounter(servermon.DBQueryErrorCount, &err, op)

	var filtersSQL string
	var args []any
	for i, filter := range filters {
		raw, err := json.Marshal(filter.Value)
		if err != nil {
			return nil, errors.Codef(errors.CodeBadRequest, "metadata value is not JSON: %w", err)
		}
		if i > 0 {
			filtersSQL += " OR "
		}
		filtersSQL += "(entity_field_id IN (SELECT id FROM inventory_entity_fields WHERE field_id = (SELECT id FROM inventory_fields WHERE display_name = ?)) AND value @> ?)"
		args = append(args, filter.Field, dbmodel.JSON(raw))
	}

	query := d.DB.WithContext(ctx).
		Preload("Model").
		Where("entity_type = ?", entityType)
	query = query.Where("model_id IN (SELECT id FROM models WHERE uuid IN ?)", modelUUIDs)
	if len(filters) > 0 {
		query = query.Where("("+filtersSQL+")", args...)
	}
	var rows []dbmodel.Metadata
	err = query.Distinct("model_id, application_name").Find(&rows).Error
	if err != nil {
		return nil, dbError(err)
	}

	entities := make([]entity, 0, len(rows))
	for _, row := range rows {
		entities = append(entities, entity{ModelUUID: row.Model.UUID.String, Application: row.ApplicationName})
	}
	return entities, nil
}
