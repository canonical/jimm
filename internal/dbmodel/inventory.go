// Copyright 2026 Canonical.

package dbmodel

import (
	"database/sql"
)

// EntityType identifies the kind of entity an inventory definition applies to.
type EntityType string

const (
	EntityTypeModel       EntityType = "model"
	EntityTypeApplication EntityType = "application"
)

// InventoryEntityType identifies an entity that can have inventory fields.
type InventoryEntityType struct {
	ID   uint `gorm:"primarykey"`
	Name EntityType
}

// InventoryFieldType describes how values of an inventory field validate.
type InventoryFieldType struct {
	ID             uint `gorm:"primarykey"`
	Name           string
	JSONType       string
	ValidationExpr sql.NullString
	Format         sql.NullString
	MinValue       sql.NullFloat64
	MaxValue       sql.NullFloat64
	MaxLength      int  `gorm:"default:1000"`
	AllowedValues  JSON `gorm:"type:jsonb"`
}

// InventoryField defines a reusable inventory field.
type InventoryField struct {
	ID          uint `gorm:"primarykey"`
	DisplayName string
	FieldTypeID uint
	FieldType   InventoryFieldType `gorm:"foreignkey:FieldTypeID;references:ID"`
	Purpose     sql.NullString
}

// InventoryEntityField assigns a field to an entity type with a value limit.
type InventoryEntityField struct {
	ID           uint `gorm:"primarykey"`
	EntityTypeID uint
	EntityType   InventoryEntityType `gorm:"foreignkey:EntityTypeID;references:ID"`
	FieldID      uint
	Field        InventoryField `gorm:"foreignkey:FieldID;references:ID"`
	Limit        int            `gorm:"default:1"`
}

// Metadata stores one JSON value for a field on a model or one of its applications.
// EntityFieldID selects the field; Value is the JSON value stored for it.
// Field is populated on reads.
type Metadata struct {
	EntityType      EntityType           `gorm:"primarykey"`
	ModelID         uint                 `gorm:"primarykey"`
	ApplicationName string               `gorm:"primarykey"`
	EntityFieldID   uint                 `gorm:"primarykey"`
	EntityField     InventoryEntityField `gorm:"foreignkey:EntityFieldID;references:ID"`
	Model           Model                `gorm:"foreignkey:ModelID;references:ID"`
	Value           JSON                 `gorm:"type:jsonb"`
	Field           string               `gorm:"-:migration;<-:false"`
}
