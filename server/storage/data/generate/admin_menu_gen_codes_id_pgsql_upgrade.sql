-- For a custom prefix, set hotgo.menu_table in the same session before running:
-- SET hotgo.menu_table = 'custom_admin_menu';
DO $$
DECLARE
    menu_table regclass := COALESCE(NULLIF(current_setting('hotgo.menu_table', true), ''), 'hg_admin_menu')::regclass;
    index_name text;
BEGIN
    SELECT relname || '_gen_codes_id' INTO index_name FROM pg_class WHERE oid = menu_table;
    EXECUTE format('ALTER TABLE %s ADD COLUMN IF NOT EXISTS gen_codes_id BIGINT NULL', menu_table);
    EXECUTE format('COMMENT ON COLUMN %s.gen_codes_id IS %L', menu_table, '生成配置归属ID');
    EXECUTE format('CREATE INDEX IF NOT EXISTS %I ON %s (gen_codes_id)', index_name, menu_table);
END;
$$;
