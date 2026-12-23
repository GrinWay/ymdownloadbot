FROM golang:1.27.1-trixie

# Аргумент чисто для инвалидации docker cache
ARG CERT_RENEWAL_ANY_VALUE

WORKDIR /app

RUN go install github.com/air-verse/air@v1.67.4

# OpenSSL
RUN apt-get update \
    && apt-get install -y --no-install-recommends openssl \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /certs \
    && openssl req -x509 -newkey rsa:2048 -sha256 -days 365 -nodes \
        -keyout /certs/localhost.key \
        -out /certs/localhost.crt \
        -subj "/CN=localhost" \
        -addext "subjectAltName=DNS:localhost,IP:127.0.0.1" \
    && chmod 600 /certs/localhost.key

# Копируем go.mod и go.sum из корня проекта
COPY ./src/ymdownloadbot/go.mod .

RUN go mod download

CMD ["air", "-c", "./docker/dev/ymdownloadbot/air.toml"]