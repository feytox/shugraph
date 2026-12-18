FROM node:22-alpine AS builder
WORKDIR /app
RUN corepack enable

COPY pnpm-lock.yaml pnpm-workspace.yaml package.json tsconfig.base.json ./
COPY graph-frontapp/package.json ./graph-frontapp/
COPY graph-admin-frontapp/package.json ./graph-admin-frontapp/
COPY packages/app-header/package.json ./packages/app-header/
COPY packages/graph-api/package.json ./packages/graph-api/
RUN pnpm install --frozen-lockfile

COPY packages/ ./packages/
COPY graph-frontapp/ ./graph-frontapp/
RUN pnpm --filter graph-frontapp build

FROM nginxinc/nginx-unprivileged:alpine AS runner

COPY --from=builder /app/graph-frontapp/dist /usr/share/nginx/html
COPY graph-frontapp/default.conf /etc/nginx/conf.d/default.conf

EXPOSE 8080

CMD ["nginx", "-g", "daemon off;"]
