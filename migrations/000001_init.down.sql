-- Rollback initial migration

DROP TRIGGER IF EXISTS update_items_updated_at ON items;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP INDEX IF EXISTS idx_items_created_at;
DROP TABLE IF EXISTS items;
