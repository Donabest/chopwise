
CREATE TABLE foods (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    slug VARCHAR(180) NOT NULL UNIQUE,
    description TEXT,
    estimated_price BIGINT,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    category VARCHAR(100) NOT NULL,
    image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT foods_price_positive
        CHECK (estimated_price IS NULL OR estimated_price >= 0)
);
