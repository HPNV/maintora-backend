-- Drop the update_updated_at_column function (this is not dropped automatically by CASCADE)
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP EXTENSION "uuid-ossp";
-- Drop all tables in reverse order (due to foreign key constraints)
-- Order is important to avoid foreign key constraint violations
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS activity_logs CASCADE;
DROP TABLE IF EXISTS attachments CASCADE;
DROP TABLE IF EXISTS comments CASCADE;
DROP TABLE IF EXISTS maintenance_history CASCADE;
DROP TABLE IF EXISTS checklist_results CASCADE;
DROP TABLE IF EXISTS work_orders CASCADE;
DROP TABLE IF EXISTS maintenance_schedules CASCADE;
DROP TABLE IF EXISTS maintenance_schedule_templates CASCADE;
DROP TABLE IF EXISTS checklist_templates CASCADE;
DROP TABLE IF EXISTS assets CASCADE;
DROP TABLE IF EXISTS asset_locations CASCADE;
DROP TABLE IF EXISTS asset_categories CASCADE;
DROP TABLE IF EXISTS employees CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS companies CASCADE;

-- Drop all enum types
DROP TYPE IF EXISTS user_role CASCADE;
DROP TYPE IF EXISTS user_status CASCADE;
DROP TYPE IF EXISTS employee_status CASCADE;
DROP TYPE IF EXISTS asset_status CASCADE;
DROP TYPE IF EXISTS asset_health CASCADE;
DROP TYPE IF EXISTS priority CASCADE;
DROP TYPE IF EXISTS frequency CASCADE;
DROP TYPE IF EXISTS work_order_status CASCADE;
DROP TYPE IF EXISTS checklist_status CASCADE;
DROP TYPE IF EXISTS maintenance_result CASCADE;

-- Drop the uuid-ossp extension (if we installed it)
-- Note: Be careful with this in production as other extensions might depend on it
DROP EXTENSION IF EXISTS "uuid-ossp";