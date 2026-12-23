# syntax=docker/dockerfile:1
# Se construye desde la raíz del repositorio (npm workspaces):
#   docker build -f frontend/Dockerfile .
# ---- build ----
FROM node:26-alpine AS build
WORKDIR /app
# Solo los manifiestos primero: la capa de dependencias se reutiliza mientras no cambien.
COPY package.json package-lock.json ./
COPY packages/api-client/package.json packages/api-client/
COPY frontend/package.json frontend/
COPY mobile/package.json mobile/
RUN --mount=type=cache,target=/root/.npm npm ci -w orbita-web -w @orbita/api-client --include-workspace-root=false
COPY packages/api-client packages/api-client
COPY frontend frontend
RUN npm run build -w orbita-web

# ---- runtime: nginx sin privilegios sirve el SPA y hace proxy de /api ----
FROM nginxinc/nginx-unprivileged:1.31-alpine
COPY frontend/nginx.conf /etc/nginx/conf.d/default.conf
COPY frontend/security-headers.conf /etc/nginx/security-headers.conf
COPY --from=build /app/frontend/dist /usr/share/nginx/html
EXPOSE 8080
