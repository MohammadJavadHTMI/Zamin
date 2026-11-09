CREATE TABLE user_documents (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL REFERENCES users(id),

    document_type VARCHAR(50) NOT NULL,
    file_url TEXT NOT NULL,

    status VARCHAR(30) NOT NULL DEFAULT 'pending',

    verified_by BIGINT REFERENCES users(id),
    verified_at TIMESTAMPTZ,

    rejection_reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);