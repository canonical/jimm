-- Removes soft delete from cloud_region_controller_priorities, and allows a
-- controller at most one priority per cloud region.

-- Delete soft-deleted priorities before removing soft-delete support.
DELETE FROM cloud_region_controller_priorities WHERE deleted_at IS NOT NULL;
DROP INDEX IF EXISTS idx_cloud_region_controller_priorities_deleted_at;
ALTER TABLE cloud_region_controller_priorities DROP COLUMN deleted_at;

-- Delete duplicate priorities, keeping the highest priority, then the
-- lowest id.
DELETE FROM cloud_region_controller_priorities
WHERE id IN (
    SELECT id FROM (
        SELECT id, row_number() OVER (
            PARTITION BY cloud_region_id, controller_id
            ORDER BY priority DESC, id ASC
        ) AS row_num
        FROM cloud_region_controller_priorities
    ) ranked
    WHERE row_num > 1
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_cloud_region_controller_priorities_region_controller
    ON cloud_region_controller_priorities (cloud_region_id, controller_id);
