# =============================================================================
# Estágio 1: Build do React
# =============================================================================
FROM node:20-alpine AS builder

WORKDIR /app

# Copia dependências primeiro (aproveita cache de camadas)
COPY package.json package-lock.json* ./
RUN npm install

# Copia o resto do código e gera o build de produção
COPY . .
RUN npm run build

# =============================================================================
# Estágio 2: Servidor Nginx
# A pasta dist/ gerada pelo Vite é copiada para o Nginx.
# =============================================================================
FROM nginx:alpine

# Remove a configuração padrão do Nginx
RUN rm /etc/nginx/conf.d/default.conf

# Copia nossa configuração customizada
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copia os arquivos estáticos do build
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
