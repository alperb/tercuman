-- Superusers bypass row-level security even with FORCE, so the application runs
-- as an ordinary role that owns its database (ADR 0012).
CREATE ROLE tercuman LOGIN PASSWORD 'tercuman' NOSUPERUSER NOBYPASSRLS;
CREATE DATABASE tercuman OWNER tercuman;
CREATE DATABASE tercuman_test OWNER tercuman;
