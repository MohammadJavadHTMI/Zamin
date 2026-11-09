CREATE TABLE lands (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    area_sqm NUMERIC(12,2) NOT NULL CHECK (area_sqm > 0),
    price BIGINT NOT NULL CHECK (price > 0),
    address TEXT,
    latitude NUMERIC(10,7) NOT NULL CHECK (latitude BETWEEN 24 AND 40),
    longitude NUMERIC(10,7) NOT NULL CHECK (longitude BETWEEN 44 AND 64),
    map_link TEXT,
    status VARCHAR(30) NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'reserved', 'sold')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);