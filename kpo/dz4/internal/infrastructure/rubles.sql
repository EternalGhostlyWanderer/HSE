-- Старые тома хранят целые копейки. Проверка типа делает перевод однократным.
DO $$
DECLARE
    col record;
    migrated boolean := false;
BEGIN
    FOR col IN
        SELECT table_name, column_name FROM information_schema.columns
        WHERE table_schema=current_schema() AND data_type='bigint'
          AND (table_name,column_name) IN (('orders','amount'),('accounts','balance'),('operations','amount'))
    LOOP
        EXECUTE format('ALTER TABLE %I ALTER COLUMN %I TYPE NUMERIC(19,2) USING %I * 0.01',
                       col.table_name,col.column_name,col.column_name);
        migrated := true;
    END LOOP;
    IF migrated THEN
        UPDATE outbox SET payload = payload || jsonb_build_object(
            'currency','RUB','amount',(payload->>'amount')::bigint * 0.01)
        WHERE NOT (payload ? 'currency');
        IF to_regclass('inbox') IS NOT NULL THEN
            UPDATE inbox SET payload = payload || jsonb_build_object(
                'currency','RUB','amount',(payload->>'amount')::bigint * 0.01)
            WHERE NOT (payload ? 'currency');
        END IF;
    END IF;
END $$;
