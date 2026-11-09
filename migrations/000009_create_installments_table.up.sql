CREATE TABLE installments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    preorder_id BIGINT NOT NULL
        REFERENCES preorders(id) ON DELETE RESTRICT,

    installment_number INTEGER NOT NULL
        CHECK (installment_number > 0),

    amount BIGINT NOT NULL
        CHECK (amount > 0),

    due_date DATE NOT NULL,

    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'paid', 'overdue', 'cancelled')),

    paid_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (preorder_id, installment_number)
);

CREATE INDEX idx_installments_preorder_id
    ON installments(preorder_id);

CREATE INDEX idx_installments_due_date
    ON installments(due_date);