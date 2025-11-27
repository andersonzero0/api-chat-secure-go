-- Tabela principal de usuários por ID
CREATE TABLE IF NOT EXISTS users_by_id (
    id UUID PRIMARY KEY,
    username TEXT,
    password TEXT,
    public_key TEXT,
    created_at TIMESTAMP
);

-- Tabela para buscar usuários por username (índice secundário)
CREATE TABLE IF NOT EXISTS users_by_username (
    username TEXT PRIMARY KEY,
    id UUID
);

