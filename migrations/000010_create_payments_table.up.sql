CREATE TABLE payments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    preorder_id BIGINT NOT NULL
        REFERENCES preorders(id) ON DELETE RESTRICT,

    installment_id BIGINT
        REFERENCES installments(id) ON DELETE RESTRICT,

    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,

    amount BIGINT NOT NULL
        CHECK (amount > 0),

    tracking_code VARCHAR(100) UNIQUE,

    gateway VARCHAR(50) NOT NULL,

    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'successful', 'failed', 'refunded')),

    paid_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_preorder_id
    ON payments(preorder_id);

CREATE INDEX idx_payments_installment_id
    ON payments(installment_id);

CREATE INDEX idx_payments_user_id
    ON payments(user_id);