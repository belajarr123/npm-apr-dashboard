FROM node:20-alpine AS builder
WORKDIR /app

# Copy package files dulu untuk cache npm install
COPY package*.json ./
RUN npm install

# Copy config files
COPY tsconfig*.json ./
COPY vite.config.ts ./
COPY tailwind.config.js ./
COPY postcss.config.cjs ./

# Copy index.html (required by Vite at root)
COPY index.html ./

# Copy source code
COPY src ./src
COPY public ./public

# Build
RUN npm run build

FROM nginx:alpine

# Copy custom nginx config
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copy built files
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
