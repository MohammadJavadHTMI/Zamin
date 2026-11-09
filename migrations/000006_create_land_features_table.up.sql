CREATE TABLE land_features (
    land_id BIGINT NOT NULL
        REFERENCES lands(id) ON DELETE CASCADE,

    feature_id BIGINT NOT NULL
        REFERENCES features(id) ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (land_id, feature_id)
);

CREATE INDEX idx_land_features_feature_id
    ON land_features(feature_id);