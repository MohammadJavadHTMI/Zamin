CREATE TABLE payment_transactions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    payment_id BIGINT NOT NULL
        REFERENCES payments(id) ON DELETE RESTRICT,

    gateway_transaction_id VARCHAR(150) UNIQUE,

    request_data JSONB,
    response_data JSONB,

    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'successful', 'failed')),

    error_message TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payment_transactions_payment_id
    ON payment_transactions(payment_id);