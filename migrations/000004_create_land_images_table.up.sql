
CREATE TABLE land_images (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    land_id BIGINT NOT NULL
        REFERENCES lands(id) ON DELETE CASCADE,

    storage_key TEXT NOT NULL UNIQUE,

    alt_text TEXT,

    sort_order INTEGER NOT NULL DEFAULT 0
        CHECK (sort_order >= 0),

    is_primary BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_land_images_land_id
    ON land_images(land_id);

CREATE UNIQUE INDEX idx_land_images_primary
    ON land_images(land_id)
    WHERE is_primary = TRUE;
