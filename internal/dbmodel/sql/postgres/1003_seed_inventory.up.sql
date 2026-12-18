-- Seeds the inventory definitions. These rows are data, not schema: they may be
-- edited or extended through SQL without a new migration.
INSERT INTO inventory_entity_types (name) VALUES ('model'), ('application') ON CONFLICT (name) DO NOTHING;
INSERT INTO inventory_field_types (name, json_type, format, min_value, max_value, allowed_values) VALUES
    ('Email', 'string', 'email', NULL, NULL, NULL),
    ('Percentage', 'number', NULL, 0, 100, NULL),
    ('Environment', 'string', NULL, NULL, NULL, '["dev", "staging", "prod"]')
    ON CONFLICT (name) DO NOTHING;
INSERT INTO inventory_fields (display_name, field_type_id, purpose) VALUES
    ('Owner', (SELECT id FROM inventory_field_types WHERE name = 'Email'), 'Individual or team responsible for providing this service'),
    ('SLA', (SELECT id FROM inventory_field_types WHERE name = 'Percentage'), 'Service level agreement percentage'),
    ('Environment', (SELECT id FROM inventory_field_types WHERE name = 'Environment'), 'Deployment environments the entity is part of')
    ON CONFLICT (display_name) DO NOTHING;
INSERT INTO inventory_entity_fields (entity_type_id, field_id, "limit") VALUES
    ((SELECT id FROM inventory_entity_types WHERE name = 'model'), (SELECT id FROM inventory_fields WHERE display_name = 'Owner'), 1),
    ((SELECT id FROM inventory_entity_types WHERE name = 'application'), (SELECT id FROM inventory_fields WHERE display_name = 'SLA'), 1),
    ((SELECT id FROM inventory_entity_types WHERE name = 'model'), (SELECT id FROM inventory_fields WHERE display_name = 'Environment'), 3),
    ((SELECT id FROM inventory_entity_types WHERE name = 'application'), (SELECT id FROM inventory_fields WHERE display_name = 'Environment'), 3)
    ON CONFLICT (entity_type_id, field_id) DO NOTHING;
