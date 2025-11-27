#!/bin/bash

# Script para executar todas as migrações do Cassandra
# Uso: ./execute-migrations.sh [keyspace]

KEYSPACE="${1:-api_chat_secure}"
MIGRATIONS_DIR="$(dirname "$0")"

echo "========================================"
echo "Executando Migrações do Cassandra"
echo "========================================"
echo "Keyspace: $KEYSPACE"
echo ""

# Verificar se o Cassandra está rodando
echo "Verificando conexão com Cassandra..."
if ! cqlsh -e "DESCRIBE KEYSPACES" > /dev/null 2>&1; then
    echo "❌ Erro: Não foi possível conectar ao Cassandra"
    echo "   Verifique se o Cassandra está rodando:"
    echo "   docker-compose up -d"
    exit 1
fi
echo "✅ Cassandra está rodando"
echo ""

# Criar keyspace se não existir
echo "Criando keyspace (se não existir)..."
cqlsh -e "CREATE KEYSPACE IF NOT EXISTS $KEYSPACE WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};"
if [ $? -eq 0 ]; then
    echo "✅ Keyspace criado/verificado"
else
    echo "❌ Erro ao criar keyspace"
    exit 1
fi
echo ""

# Executar migrações em ordem
echo "Executando migrações..."
echo ""

MIGRATIONS=(
    "001_create_users_tables.cql"
    "002_create_messages_table.cql"
    "003_add_public_key_column.cql"
)

for migration in "${MIGRATIONS[@]}"; do
    migration_file="$MIGRATIONS_DIR/$migration"

    if [ ! -f "$migration_file" ]; then
        echo "⚠️  Arquivo não encontrado: $migration"
        continue
    fi

    echo "Executando: $migration"
    cqlsh -k "$KEYSPACE" -f "$migration_file"

    if [ $? -eq 0 ]; then
        echo "✅ $migration executado com sucesso"
    else
        echo "❌ Erro ao executar $migration"
        exit 1
    fi
    echo ""
done

echo "========================================"
echo "✅ Todas as migrações foram executadas!"
echo "========================================"
echo ""

# Mostrar schema criado
echo "Schema das tabelas criadas:"
echo ""
cqlsh -k "$KEYSPACE" -e "DESCRIBE TABLES;"
echo ""

echo "Para verificar o schema completo de uma tabela:"
echo "  cqlsh -k $KEYSPACE -e 'DESCRIBE TABLE users_by_id;'"
echo "  cqlsh -k $KEYSPACE -e 'DESCRIBE TABLE messages;'"

