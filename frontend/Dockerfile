# syntax=docker/dockerfile:1

# ---- Build stage ----
FROM node:22.13.0-alpine AS build
WORKDIR /app

# Install the pinned pnpm version for reproducible installs.
RUN npm install -g pnpm@10.12.1

# Install deps first so this layer is cached until the lockfile changes.
COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile

COPY . .
RUN pnpm build

# ---- Runtime stage ----
FROM nginx:1.27.3-alpine AS runtime

# wget (busybox) powers the container healthcheck.
RUN apk add --no-cache wget

COPY nginx/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --quiet --spider http://127.0.0.1:8080/ || exit 1

# nginx:alpine already runs its master as root and workers as nginx; the
# default entrypoint stays in the foreground for container supervision.
CMD ["nginx", "-g", "daemon off;"]
