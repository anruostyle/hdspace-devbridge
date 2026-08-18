# Multi-stage build for devbridge-dashboard
# Stage 1: build
FROM node:20-alpine AS builder

WORKDIR /workspace

COPY components/dashboard/package.json components/dashboard/pnpm-lock.yaml* ./
RUN corepack enable && pnpm install --frozen-lockfile

COPY components/dashboard/ ./
RUN pnpm build

# Stage 2: runtime (static files served by nginx)
FROM nginx:alpine

RUN adduser -D -u 1000 devbridge

COPY --from=builder /workspace/dist /usr/share/nginx/html
COPY --from=builder /workspace/dist /usr/share/nginx/html

USER 1000

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
