FROM node:22-alpine

WORKDIR /app

COPY ./src/rutrackerapi/package*.json .

# Устанавливать зависимости именно при запуске контейнера, когда образ уже создан
CMD ["sh", "-c", "npm install && exec node --watch server.js"]