-- Keep SCS sessions intact for rollback. Laravel cookies and payloads use a different format.
CREATE TABLE laravel_sessions (
    id VARCHAR(255) PRIMARY KEY,
    user_id BIGINT,
    ip_address VARCHAR(45),
    user_agent TEXT,
    payload TEXT NOT NULL,
    last_activity TIMESTAMPTZ NOT NULL
);
CREATE INDEX laravel_sessions_user_idx ON laravel_sessions (user_id);
CREATE INDEX laravel_sessions_activity_idx ON laravel_sessions (last_activity);

-- The database cache shares authentication throttle limits across API replicas.
CREATE TABLE laravel_cache (
    key VARCHAR(255) PRIMARY KEY,
    value TEXT NOT NULL,
    expiration TIMESTAMPTZ NOT NULL
);
CREATE INDEX laravel_cache_expiry_idx ON laravel_cache (expiration);
CREATE TABLE laravel_cache_locks (
    key VARCHAR(255) PRIMARY KEY,
    owner VARCHAR(255) NOT NULL,
    expiration TIMESTAMPTZ NOT NULL
);
CREATE INDEX laravel_cache_locks_expiry_idx ON laravel_cache_locks (expiration);
