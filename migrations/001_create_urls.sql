CREATE TABLE IF NOT EXISTS urls (
    id BIGSERIAL PRIMARY KEY,
    original_url TEXT NOT NULL,
    short_code VARCHAR(10) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT urls_original_url_key UNIQUE (original_url),
    CONSTRAINT urls_short_code_key UNIQUE (short_code),
    CONSTRAINT urls_short_code_length_check CHECK (length(short_code) = 10)
);
