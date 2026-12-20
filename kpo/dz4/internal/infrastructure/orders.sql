CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY,
    user_id BIGINT NOT NULL,
    amount NUMERIC(19,2) NOT NULL CHECK (amount > 0),
    description TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('NEW','FINISHED','CANCELLED'))
);

ALTER TABLE outbox ADD COLUMN IF NOT EXISTS failure_reason TEXT;
ALTER TABLE outbox ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- На существующем томе восстанавливаем ссылку один раз по прежнему правилу.
-- Если у заказа нет ни одной попытки, миграция завершится ошибкой.
ALTER TABLE orders ADD COLUMN IF NOT EXISTS current_attempt UUID;
UPDATE orders o SET current_attempt = (
    SELECT message_id FROM outbox WHERE order_id=o.id ORDER BY seq DESC LIMIT 1
) WHERE current_attempt IS NULL;
ALTER TABLE orders ALTER COLUMN current_attempt SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS outbox_order_message ON outbox(order_id,message_id);
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid='orders'::regclass AND conname='order_attempt_fk') THEN
        -- При создании заказа событие вставляется вторым в той же транзакции.
        ALTER TABLE orders ADD CONSTRAINT order_attempt_fk
            FOREIGN KEY (id,current_attempt) REFERENCES outbox(order_id,message_id)
            DEFERRABLE INITIALLY DEFERRED;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid='outbox'::regclass AND conname='attempt_order_fk') THEN
        ALTER TABLE outbox ADD CONSTRAINT attempt_order_fk FOREIGN KEY (order_id) REFERENCES orders(id);
    END IF;
END $$;
