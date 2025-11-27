-- Adicionar coluna public_key à tabela users_by_id (caso não exista)
-- Nota: Se a coluna já existir, este comando será ignorado pelo Cassandra 3.x+

ALTER TABLE users_by_id ADD public_key TEXT;

-- Observação: Não é necessário adicionar public_key em users_by_username
-- pois essa tabela é apenas um índice para buscar o ID pelo username

