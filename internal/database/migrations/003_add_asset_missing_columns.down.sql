ALTER TABLE assets DROP COLUMN IF EXISTS asset_tag;
ALTER TABLE assets DROP COLUMN IF EXISTS expected_life_years;
ALTER TABLE assets DROP COLUMN IF EXISTS qr_code_data;
ALTER TABLE assets DROP COLUMN IF EXISTS last_maintenance_date;
ALTER TABLE assets DROP COLUMN IF EXISTS next_maintenance_date;
