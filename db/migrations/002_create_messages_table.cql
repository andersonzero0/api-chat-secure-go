-- Tabela de mensagens
CREATE TABLE IF NOT EXISTS messages (
    id UUID PRIMARY KEY,
    sender_id UUID,
    receiver_id UUID,
    content TEXT,
    created_at TIMESTAMP
);

-- Índice para buscar mensagens por remetente
CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages (sender_id);

-- Índice para buscar mensagens por destinatário
CREATE INDEX IF NOT EXISTS idx_messages_receiver ON messages (receiver_id);

