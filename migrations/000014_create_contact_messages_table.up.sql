CREATE TABLE contact_messages (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT REFERENCES users(id),

    name VARCHAR(150) NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(20),

    subject VARCHAR(255),
    message TEXT NOT NULL,

    status VARCHAR(30) NOT NULL DEFAULT 'unread',

    answered_by BIGINT REFERENCES users(id),
    answered_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);