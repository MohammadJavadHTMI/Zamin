CREATE TABLE preorders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    land_id BIGINT NOT NULL
        REFERENCES lands(id) ON DELETE RESTRICT,

    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,

    amount BIGINT NOT NULL CHECK (amount > 0),

    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'confirmed', 'cancelled', 'completed')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_preorders_land_id ON preorders(land_id);
CREATE INDEX idx_preorders_user_id ON preorders(user_id);