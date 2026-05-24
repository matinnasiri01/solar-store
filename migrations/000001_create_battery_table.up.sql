CREATE TABLE IF NOT EXISTS battery (
                                        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sku VARCHAR(100) UNIQUE NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,

    -- Basic info
    name VARCHAR(255) NOT NULL,
    model VARCHAR(100) NOT NULL,
    brand VARCHAR(100) NOT NULL,
    technology VARCHAR(50) NOT NULL,

    -- Technical specs
    capacity_ah INT NOT NULL,
    voltage INT NOT NULL,
    energy_kwh FLOAT NOT NULL,

    -- Physical specs
    dimension VARCHAR(100),
    weight_kg INT,

    -- Performance
    dod VARCHAR(10),
    temperature VARCHAR(100),
    cycle INT,
    ip VARCHAR(10),
    installation VARCHAR(50),

    -- Pricing
    base_price BIGINT NOT NULL,
    discount_percent FLOAT DEFAULT 0,
    final_price BIGINT NOT NULL,

    -- Warranty
    warranty_months INT DEFAULT 12,

    -- Status
    is_active BOOLEAN DEFAULT true,
    is_available BOOLEAN DEFAULT false,

    -- Media
    images TEXT[] DEFAULT '{}',
    catalog TEXT,

    -- SEO
    meta_title TEXT,
    meta_desc TEXT,

    -- Timestamps
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP