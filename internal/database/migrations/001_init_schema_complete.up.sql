-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ===========================================
-- ENUM TYPES
-- ===========================================

-- User Role
CREATE TYPE user_role AS ENUM ('ADMIN', 'EMPLOYEE');

-- User Status
CREATE TYPE user_status AS ENUM ('ACTIVE', 'INACTIVE');

-- Employee Status
CREATE TYPE employee_status AS ENUM ('ACTIVE', 'LEAVE', 'INACTIVE');

-- Asset Status
CREATE TYPE asset_status AS ENUM ('ACTIVE', 'UNDER_MAINTENANCE', 'BROKEN', 'RETIRED');

-- Asset Health
CREATE TYPE asset_health AS ENUM ('EXCELLENT', 'GOOD', 'WARNING', 'CRITICAL');

-- Priority
CREATE TYPE priority AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL');

-- Frequency
CREATE TYPE frequency AS ENUM ('DAILY', 'WEEKLY', 'MONTHLY', 'QUARTERLY', 'YEARLY');

-- Work Order Status
CREATE TYPE work_order_status AS ENUM ('SCHEDULED', 'IN_PROGRESS', 'WAITING_VERIFICATION', 'REVISION_REQUIRED', 'COMPLETED', 'CANCELLED');

-- Checklist Status
CREATE TYPE checklist_status AS ENUM ('PASSED', 'FAILED', 'NOT_APPLICABLE');

-- Maintenance Result
CREATE TYPE maintenance_result AS ENUM ('PASSED', 'FAILED', 'REPAIR_REQUIRED');

-- ===========================================
-- TABLES
-- ===========================================

-- Companies
CREATE TABLE companies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    logo_url TEXT,
    email VARCHAR(255),
    phone VARCHAR(50),
    address TEXT,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    subscription_plan VARCHAR(100),
    subscription_status VARCHAR(50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for companies
CREATE INDEX idx_companies_name ON companies(name);
CREATE INDEX idx_companies_subscription_status ON companies(subscription_status);
CREATE INDEX idx_companies_deleted_at ON companies(deleted_at) WHERE deleted_at IS NOT NULL;

-- Users
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    employee_id UUID REFERENCES employees(id) ON DELETE SET NULL,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role user_role NOT NULL,
    status user_status NOT NULL DEFAULT 'ACTIVE',
    last_login TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for users
CREATE INDEX idx_users_company_id ON users(company_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_deleted_at ON users(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_users_company_id_status ON users(company_id, status) WHERE deleted_at IS NULL;

-- Employees
CREATE TABLE employees (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    employee_code VARCHAR(50) NOT NULL UNIQUE,
    full_name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    email VARCHAR(255),
    department VARCHAR(100),
    position VARCHAR(100),
    avatar_url TEXT,
    hire_date DATE,
    status employee_status NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for employees
CREATE INDEX idx_employees_company_id ON employees(company_id);
CREATE INDEX idx_employees_user_id ON employees(user_id);
CREATE INDEX idx_employees_employee_code ON employees(employee_code);
CREATE INDEX idx_employees_status ON employees(status);
CREATE INDEX idx_employees_deleted_at ON employees(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_employees_company_id_status ON employees(company_id, status) WHERE deleted_at IS NULL;

-- Asset Categories
CREATE TABLE asset_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for asset_categories
CREATE INDEX idx_asset_categories_company_id ON asset_categories(company_id);
CREATE INDEX idx_asset_categories_name ON asset_categories(name);
CREATE INDEX idx_asset_categories_deleted_at ON asset_categories(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE UNIQUE INDEX uq_asset_categories_company_name ON asset_categories(company_id, name) WHERE deleted_at IS NULL;

-- Asset Locations
CREATE TABLE asset_locations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL,
    building VARCHAR(100),
    floor VARCHAR(50),
    room VARCHAR(50),
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for asset_locations
CREATE INDEX idx_asset_locations_company_id ON asset_locations(company_id);
CREATE INDEX idx_asset_locations_name ON asset_locations(name);
CREATE INDEX idx_asset_locations_building_floor_room ON asset_locations(building, floor, room);
CREATE INDEX idx_asset_locations_deleted_at ON asset_locations(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE UNIQUE INDEX uq_asset_locations_company_name ON asset_locations(company_id, name) WHERE deleted_at IS NULL;

-- Assets
CREATE TABLE assets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    category_id UUID REFERENCES asset_categories(id) ON DELETE SET NULL,
    location_id UUID REFERENCES asset_locations(id) ON DELETE SET NULL,
    asset_code VARCHAR(100) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    serial_number VARCHAR(255),
    manufacturer VARCHAR(255),
    model VARCHAR(255),
    purchase_date DATE,
    purchase_price DECIMAL(15, 2),
    warranty_until DATE,
    status asset_status NOT NULL DEFAULT 'ACTIVE',
    health_status asset_health NOT NULL DEFAULT 'GOOD',
    image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for assets
CREATE INDEX idx_assets_company_id ON assets(company_id);
CREATE INDEX idx_assets_category_id ON assets(category_id);
CREATE INDEX idx_assets_location_id ON assets(location_id);
CREATE INDEX idx_assets_asset_code ON assets(asset_code);
CREATE INDEX idx_assets_status ON assets(status);
CREATE INDEX idx_assets_health_status ON assets(health_status);
CREATE INDEX idx_assets_deleted_at ON assets(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE UNIQUE INDEX uq_assets_company_asset_code ON assets(company_id, asset_code) WHERE deleted_at IS NULL;

-- Maintenance Schedule Templates
CREATE TABLE maintenance_schedule_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    frequency frequency NOT NULL,
    interval_value INTEGER NOT NULL CHECK (interval_value > 0),
    estimated_duration_minutes INTEGER NOT NULL CHECK (estimated_duration_minutes > 0),
    priority priority NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for maintenance_schedule_templates
CREATE INDEX idx_maintenance_schedule_templates_company_id ON maintenance_schedule_templates(company_id);
CREATE INDEX idx_maintenance_schedule_templates_name ON maintenance_schedule_templates(name);
CREATE INDEX idx_maintenance_schedule_templates_frequency ON maintenance_schedule_templates(frequency);
CREATE INDEX idx_maintenance_schedule_templates_priority ON maintenance_schedule_templates(priority);
CREATE INDEX idx_maintenance_schedule_templates_deleted_at ON maintenance_schedule_templates(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE UNIQUE INDEX uq_maintenance_schedule_templates_company_name ON maintenance_schedule_templates(company_id, name) WHERE deleted_at IS NULL;

-- Checklist Templates
CREATE TABLE checklist_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    maintenance_template_id UUID NOT NULL REFERENCES maintenance_schedule_templates(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    required_photo BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for checklist_templates
CREATE INDEX idx_checklist_templates_maintenance_template_id ON checklist_templates(maintenance_template_id);
CREATE INDEX idx_checklist_templates_sort_order ON checklist_templates(sort_order);
CREATE INDEX idx_checklist_templates_required_photo ON checklist_templates(required_photo);
CREATE INDEX idx_checklist_templates_deleted_at ON checklist_templates(deleted_at) WHERE deleted_at IS NOT NULL;

-- Maintenance Schedules
CREATE TABLE maintenance_schedules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE RESTRICT,
    maintenance_template_id UUID NOT NULL REFERENCES maintenance_schedule_templates(id) ON DELETE RESTRICT,
    assigned_employee_id UUID REFERENCES employees(id) ON DELETE SET NULL,
    next_due_date TIMESTAMPTZ NOT NULL,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for maintenance_schedules
CREATE INDEX idx_maintenance_schedules_company_id ON maintenance_schedules(company_id);
CREATE INDEX idx_maintenance_schedules_asset_id ON maintenance_schedules(asset_id);
CREATE INDEX idx_maintenance_schedules_maintenance_template_id ON maintenance_schedules(maintenance_template_id);
CREATE INDEX idx_maintenance_schedules_assigned_employee_id ON maintenance_schedules(assigned_employee_id);
CREATE INDEX idx_maintenance_schedules_next_due_date ON maintenance_schedules(next_due_date);
CREATE INDEX idx_maintenance_schedules_is_active ON maintenance_schedules(is_active);
CREATE INDEX idx_maintenance_schedules_deleted_at ON maintenance_schedules(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_maintenance_schedules_company_id_is_active ON maintenance_schedules(company_id, is_active) WHERE deleted_at IS NULL;

-- Work Orders
CREATE TABLE work_orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE RESTRICT,
    schedule_id UUID REFERENCES maintenance_schedules(id) ON DELETE SET NULL,
    assigned_employee_id UUID REFERENCES employees(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    priority priority NOT NULL,
    status work_order_status NOT NULL DEFAULT 'SCHEDULED',
    scheduled_date TIMESTAMPTZ NOT NULL,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by UUID REFERENCES employees(id) ON DELETE SET NULL,
    revision_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for work_orders
CREATE INDEX idx_work_orders_company_id ON work_orders(company_id);
CREATE INDEX idx_work_orders_asset_id ON work_orders(asset_id);
CREATE INDEX idx_work_orders_schedule_id ON work_orders(schedule_id);
CREATE INDEX idx_work_orders_assigned_employee_id ON work_orders(assigned_employee_id);
CREATE INDEX idx_work_orders_status ON work_orders(status);
CREATE INDEX idx_work_orders_priority ON work_orders(priority);
CREATE INDEX idx_work_orders_scheduled_date ON work_orders(scheduled_date);
CREATE INDEX idx_work_orders_verified_at ON work_orders(verified_at);
CREATE INDEX idx_work_orders_deleted_at ON work_orders(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_work_orders_company_id_status ON work_orders(company_id, status) WHERE deleted_at IS NULL;

-- Checklist Results
CREATE TABLE checklist_results (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    work_order_id UUID NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    checklist_template_id UUID NOT NULL REFERENCES checklist_templates(id) ON DELETE RESTRICT,
    status checklist_status NOT NULL,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for checklist_results
CREATE INDEX idx_checklist_results_work_order_id ON checklist_results(work_order_id);
CREATE INDEX idx_checklist_results_checklist_template_id ON checklist_results(checklist_template_id);
CREATE INDEX idx_checklist_results_status ON checklist_results(status);
CREATE INDEX idx_checklist_results_deleted_at ON checklist_results(deleted_at) WHERE deleted_at IS NOT NULL;

-- Attachments
CREATE TABLE attachments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    entity_type VARCHAR(50) NOT NULL, -- e.g., 'work_order', 'asset', 'employee'
    entity_id UUID NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    storage_url TEXT NOT NULL,
    mime_type VARCHAR(100),
    uploaded_by UUID REFERENCES employees(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for attachments
CREATE INDEX idx_attachments_company_id ON attachments(company_id);
CREATE INDEX idx_attachments_entity_type_entity_id ON attachments(entity_type, entity_id);
CREATE INDEX idx_attachments_uploaded_by ON attachments(uploaded_by);
CREATE INDEX idx_attachments_deleted_at ON attachments(deleted_at) WHERE deleted_at IS NOT NULL;

-- Comments
CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    work_order_id UUID NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for comments
CREATE INDEX idx_comments_work_order_id ON comments(work_order_id);
CREATE INDEX idx_comments_user_id ON comments(user_id);
CREATE INDEX idx_comments_deleted_at ON comments(deleted_at) WHERE deleted_at IS NOT NULL;

-- Notifications
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(50) NOT NULL, -- e.g., 'work_order_assigned', 'maintenance_due'
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for notifications
CREATE INDEX idx_notifications_company_id ON notifications(company_id);
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_is_read ON notifications(is_read);
CREATE INDEX idx_notifications_deleted_at ON notifications(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_notifications_user_id_is_read ON notifications(user_id, is_read) WHERE deleted_at IS NULL;

-- Activity Logs
CREATE TABLE activity_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL, -- e.g., 'CREATE', 'UPDATE', 'DELETE', 'LOGIN'
    entity_type VARCHAR(50) NOT NULL, -- e.g., 'work_order', 'asset'
    entity_id UUID NOT NULL,
    old_data JSONB,
    new_data JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for activity_logs
CREATE INDEX idx_activity_logs_company_id ON activity_logs(company_id);
CREATE INDEX idx_activity_logs_user_id ON activity_logs(user_id);
CREATE INDEX idx_activity_logs_action ON activity_logs(action);
CREATE INDEX idx_activity_logs_entity_type_entity_id ON activity_logs(entity_type, entity_id);
CREATE INDEX idx_activity_logs_created_at ON activity_logs(created_at);
CREATE INDEX idx_activity_logs_deleted_at ON activity_logs(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_activity_logs_company_id_created_at ON activity_logs(company_id, created_at) WHERE deleted_at IS NULL;

-- Maintenance History
CREATE TABLE maintenance_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE RESTRICT,
    work_order_id UUID NOT NULL REFERENCES work_orders(id) ON DELETE RESTRICT,
    employee_id UUID NOT NULL REFERENCES employees(id) ON DELETE RESTRICT,
    performed_at TIMESTAMPTZ NOT NULL,
    duration_minutes INTEGER NOT NULL CHECK (duration_minutes >= 0),
    result maintenance_result NOT NULL,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Indexes for maintenance_history
CREATE INDEX idx_maintenance_history_company_id ON maintenance_history(company_id);
CREATE INDEX idx_maintenance_history_asset_id ON maintenance_history(asset_id);
CREATE INDEX idx_maintenance_history_work_order_id ON maintenance_history(work_order_id);
CREATE INDEX idx_maintenance_history_employee_id ON maintenance_history(employee_id);
CREATE INDEX idx_maintenance_history_performed_at ON maintenance_history(performed_at);
CREATE INDEX idx_maintenance_history_result ON maintenance_history(result);
CREATE INDEX idx_maintenance_history_deleted_at ON maintenance_history(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_maintenance_history_company_id_performed_at ON maintenance_history(company_id, performed_at) WHERE deleted_at IS NULL;

-- ===========================================
-- TRIGGERS FOR UPDATED_AT
-- ===========================================

-- Function to update updated_at column
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply trigger to all tables that have updated_at column
DO $$
DECLARE
    tables TEXT[] := ARRAY[
        'companies', 'users', 'employees', 'asset_categories', 'asset_locations',
        'assets', 'maintenance_schedule_templates', 'checklist_templates',
        'maintenance_schedules', 'work_orders', 'checklist_results', 'attachments',
        'comments', 'notifications', 'activity_logs', 'maintenance_history'
    ];
    table_name TEXT;
BEGIN
    FOREACH table_name IN ARRAY tables
    LOOP
        EXECUTE format('
            DROP TRIGGER IF EXISTS update_%I_updated_at ON %I;
            CREATE TRIGGER update_%I_updated_at
            BEFORE UPDATE ON %I
            FOR EACH ROW
            WHEN (OLD.* IS DISTINCT FROM NEW.*)
            EXECUTE FUNCTION update_updated_at_column();
        ', table_name, table_name, table_name, table_name);
    END LOOP;
END $$;

-- ===========================================
-- PARTITIONING STRATEGY (SUGGESTED FOR FUTURE)
-- ===========================================
-- For large tables like work_orders, maintenance_history, activity_logs, consider partitioning by:
-- 1. company_id (for multi-tenancy) - but note: UUID makes range partitioning difficult
-- 2. Time-based partitioning (e.g., monthly) on created_at or performed_at
--
-- Example for work_orders (to be implemented when data volume justifies):
-- CREATE TABLE work_orders_2026_06 PARTITION OF work_orders
--     FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');
--
-- However, due to UUID primary key and multi-tenancy, a better approach might be:
-- Partition by company_id using a hash or list partition (if number of companies is manageable)
-- or use a composite partitioning (company_id + time) with pg_partman extension.
--
-- For now, we rely on proper indexing and monitoring.

-- ===========================================
-- BACKUP STRATEGY (SUGGESTED)
-- ===========================================
-- 1. Logical backups (pg_dump) for schema and data - done nightly
-- 2. Physical base backups (pg_basebackup) for PITR - done weekly
-- 3. WAL archiving for point-in-time recovery
-- 4. Regular backup verification
-- 5. Consider using pgBackMan or similar for automated backups
-- 6. For multi-tenancy, consider separate schemas or databases per company if isolation is required
--    (but current design uses company_id for tenancy within a single database)

-- ===========================================
-- FUTURE TABLES SUGGESTIONS
-- ===========================================
-- Inventory
--   id, company_id, name, description, sku, quantity, unit, reorder_level, location_id, etc.
-- Spare Parts
--   id, company_id, part_number, name, description, manufacturer, etc.
-- Vendors
--   id, company_id, name, contact_person, email, phone, address, etc.
-- Purchase Requests
--   id, company_id, request_date, requested_by, status, etc.
-- Purchase Orders
--   id, company_id, vendor_id, order_date, expected_delivery, status, etc.
-- Contracts
--   id, company_id, vendor_id, asset_id, start_date, end_date, terms, etc.
-- Billing
--   id, company_id, invoice_id, amount, due_date, paid_date, etc.
-- Subscription
--   id, company_id, plan_id, start_date, end_date, status, etc.
-- QR Codes
--   id, company_id, asset_id, code, generated_at, etc.
-- IoT Devices
--   id, company_id, device_id, asset_id, sensor_type, last_reading, etc.

