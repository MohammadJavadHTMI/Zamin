CREATE TABLE refunds (
    id BIGSERIAL PRIMARY KEY,

    payment_transaction_id BIGINT NOT NULL REFERENCES payment_transactions(id),

    amount BIGINT NOT NULL CHECK (amount > 0),

    status VARCHAR(30) NOT NULL DEFAULT 'pending',

    reason TEXT,

    gateway_refund_id VARCHAR(150) UNIQUE,

    request_data JSONB,
    response_data JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);