FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.23-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
COPY main.go ./
COPY internal/ ./internal/
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /netatlas .

FROM alpine:3.21
RUN addgroup -S netatlas && adduser -S -G netatlas netatlas
RUN mkdir /data && chown netatlas:netatlas /data
USER netatlas
WORKDIR /data
COPY --from=backend /netatlas /netatlas
ENV NETATLAS_ADDR=0.0.0.0:8080
ENV NETATLAS_DB=/data/netatlas.db
EXPOSE 8080
ENTRYPOINT ["/netatlas"]
