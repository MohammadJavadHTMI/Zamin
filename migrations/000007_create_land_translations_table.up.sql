CREATE TABLE land_translations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    land_id BIGINT NOT NULL
        REFERENCES lands(id) ON DELETE CASCADE,

    language_code VARCHAR(10) NOT NULL,

    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (land_id, language_code)
);