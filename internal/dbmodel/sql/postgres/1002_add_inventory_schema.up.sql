-- Inventory definitions only. Values and their validation are managed separately.
--
-- The definition tables chain together: an entity type (e.g. "model") is
-- assigned fields through inventory_entity_fields, and each field names a
-- field type that says how its values validate. For example, seeding
-- field type "Email" (string, format=email), field "Owner" of that type, and
-- an assignment of "Owner" to "model" lets a model store an Owner value.

-- Kinds of entity that can carry metadata, e.g. "model" and "application".
CREATE TABLE IF NOT EXISTS inventory_entity_types (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

-- Reusable validation rules for values, expressed as JSON Schema keywords.
CREATE TABLE IF NOT EXISTS inventory_field_types (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    -- json_type is the JSON type every value must have; the remaining columns
    -- are optional constraints applied to values of that type. Arrays are
    -- expressed through inventory_entity_fields.limit, not as a json_type.
    json_type TEXT NOT NULL DEFAULT 'string' CHECK (json_type IN ('string', 'number')),
    validation_expr TEXT,
    format TEXT,
    min_value DOUBLE PRECISION,
    max_value DOUBLE PRECISION,
    -- max_length caps string values; the default keeps index entries small.
    max_length INTEGER NOT NULL DEFAULT 1000 CHECK (max_length > 0),
    allowed_values JSONB CHECK (allowed_values IS NULL OR jsonb_typeof(allowed_values) = 'array')
);

-- Named fields that users set; each is validated by its field type.
CREATE TABLE IF NOT EXISTS inventory_fields (
    id SERIAL PRIMARY KEY,
    display_name TEXT NOT NULL UNIQUE,
    field_type_id INTEGER NOT NULL REFERENCES inventory_field_types (id),
    purpose TEXT
);

-- Assigns a field to an entity type. limit is the maximum number of values;
-- above one, the value is an array of the field type.
CREATE TABLE IF NOT EXISTS inventory_entity_fields (
    id SERIAL PRIMARY KEY,
    entity_type_id INTEGER NOT NULL REFERENCES inventory_entity_types (id),
    field_id INTEGER NOT NULL REFERENCES inventory_fields (id),
    "limit" INTEGER NOT NULL DEFAULT 1 CHECK ("limit" >= 1),
    UNIQUE (entity_type_id, field_id)
);

-- Stored metadata values. Applications live on the controller; only their
-- parent model is stored here, so application_name is empty for models.
CREATE TABLE IF NOT EXISTS metadata (
    entity_type TEXT NOT NULL REFERENCES inventory_entity_types (name),
    model_id INTEGER NOT NULL REFERENCES models (id) ON DELETE CASCADE,
    application_name TEXT NOT NULL DEFAULT '',
    entity_field_id INTEGER NOT NULL REFERENCES inventory_entity_fields (id),
    value JSONB NOT NULL,
    CHECK ((entity_type = 'model' AND application_name = '')
        OR (entity_type = 'application' AND application_name <> '')),
    PRIMARY KEY (entity_type, model_id, application_name, entity_field_id)
);

-- Metadata searches filter by value without knowing the model, so the primary
-- key cannot serve them. A GIN index supports containment on jsonb, so array
-- values can be searched by one element, and has no entry size limit.
CREATE INDEX IF NOT EXISTS idx_metadata_value ON metadata USING gin (value jsonb_path_ops);
