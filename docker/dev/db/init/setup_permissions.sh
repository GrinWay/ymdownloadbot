#!/bin/sh
set -e

# Установка прав на директорию данных
echo "Setting permissions on /var/lib/postgresql/data..."
chmod 700 /var/lib/postgresql/data

# Установка владельца директории
echo "Setting ownership on /var/lib/postgresql/data..."
chown -R postgres:postgres /var/lib/postgresql/data

echo "Permissions set successfully"