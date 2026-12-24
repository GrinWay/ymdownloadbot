## APP

### Add go dependency

```cmd
docker exec -it -u "$(id -u):$(id -g)" -w /app/src/ymdownloadbot ymdownloadbot-app-1 \
  go get github.com/go-chi/chi/v5@v5.5.0
```


## DB

### Create database

```cmd
docker exec -it ymdownloadbot-db-1 \
  sh -lc 'createdb -U "${POSTGRES_USER}" ${POSTGRES_DB}'
```

### Check if database created

```cmd
docker exec -it ymdownloadbot-db-1 \
  sh -lc 'psql -U "${POSTGRES_USER}" -d ${POSTGRES_DB} -c "\l"'
```

### Execute sql

```cmd
docker exec -it ymdownloadbot-db-1 \
  sh -lc 'psql -U "$POSTGRES_USER" -d app -c "SELECT * FROM users;"'
```

### Show all db tables

```cmd
docker exec -it ymdownloadbot-db-1 \
  sh -lc 'psql -U "$POSTGRES_USER" -d app -c "\dt"'
```


## Migration

### Create migration

```cmd
docker exec -it -u "$(id -u):$(id -g)" -w /app/src/ymdownloadbot ymdownloadbot-app-1 \
  goose -dir ../db/migration create NAME sql
```

### Up migrations

```cmd
docker exec -it -u "$(id -u):$(id -g)" -w /app/src/ymdownloadbot ymdownloadbot-app-1 \
  sh -c 'goose -dir ../db/migration postgres "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable" up'
```

### Up certain migration

```cmd
docker exec -it -u "$(id -u):$(id -g)" -w /app/src/ymdownloadbot ymdownloadbot-app-1 \
  sh -c 'goose -dir ../db/migration postgres "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable" up-to 20261224125952'
```

### Down migrations

```cmd
docker exec -it -u "$(id -u):$(id -g)" -w /app/src/ymdownloadbot ymdownloadbot-app-1 \
  sh -c 'goose -dir ../db/migration postgres "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable" down'
```

### Down certain migration

```cmd
docker exec -it -u "$(id -u):$(id -g)" -w /app/src/ymdownloadbot ymdownloadbot-app-1 \
  sh -c 'goose -dir ../db/migration postgres "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable" down-to 20261224125952'
```

### Check migrations' status

```cmd
docker exec -it -u "$(id -u):$(id -g)" -w /app/src/ymdownloadbot ymdownloadbot-app-1 \
  sh -c 'goose -dir ../db/migration postgres "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable" status'
```