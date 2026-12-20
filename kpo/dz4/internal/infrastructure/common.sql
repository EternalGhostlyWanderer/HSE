CREATE TABLE IF NOT EXISTS outbox (
 seq BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 message_id UUID UNIQUE NOT NULL, order_id UUID NOT NULL, payload JSONB NOT NULL,
 published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS outbox_pending ON outbox(seq) WHERE published_at IS NULL;
CREATE INDEX IF NOT EXISTS outbox_attempts ON outbox(order_id,seq DESC);
