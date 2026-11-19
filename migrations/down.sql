
-- Migration: migrations/000015_add_contact_messages_and_user_documents_indexes.down.sql

DROP INDEX IF EXISTS idx_contact_messages_user_id;
DROP INDEX IF EXISTS idx_contact_messages_status;
DROP INDEX IF EXISTS idx_user_documents_user_id;
-- Migration: migrations/000014_create_contact_messages_table.down.sql

DROP TABLE IF EXISTS contact_messages;
-- Migration: migrations/000013_create_user_documents_table.down.sql

DROP TABLE IF EXISTS user_documents;
-- Migration: migrations/000012_create_refunds_table.down.sql

DROP TABLE IF EXISTS refunds;
-- Migration: migrations/000011_create_payment_transactions_table.down.sql

DROP TABLE IF EXISTS payment_transactions;
-- Migration: migrations/000010_create_payments_table.down.sql

DROP TABLE IF EXISTS payments;
-- Migration: migrations/000009_create_installments_table.down.sql


-- Migration: migrations/000008_create_preorders_table.down.sql

DROP TABLE IF EXISTS preorders;
-- Migration: migrations/000007_create_land_translations_table.down.sql

DROP TABLE IF EXISTS land_translations;
-- Migration: migrations/000006_create_land_features_table.down.sql

DROP TABLE IF EXISTS land_features;
-- Migration: migrations/000005_create_land_features_table.down.sql

DROP TABLE IF EXISTS land_features;
-- Migration: migrations/000004_create_land_images_table.down.sql

DROP TABLE IF EXISTS land_images;
-- Migration: migrations/000003_create_lands_table.down.sql

DROP TABLE IF EXISTS lands;
-- Migration: migrations/000002_create_roles_table.down.sql

DROP TABLE IF EXISTS roles;
-- Migration: migrations/000001_create_users_table.down.sql

DROP TABLE IF EXISTS users;
