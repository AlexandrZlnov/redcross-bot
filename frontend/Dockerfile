# stage 1: сборка фронтенда
FROM node:22-alpine AS builder

WORKDIR /app

COPY package*.json ./

COPY package-lock.json ./

RUN npm install

COPY . .

RUN npm run build

# stage 2: отдача через Nginx
FROM nginx:alpine

RUN rm /etc/nginx/conf.d/default.conf

COPY nginx.conf /etc/nginx/conf.d/default.conf

COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 5173
CMD ["nginx", "-g", "daemon off;"]
