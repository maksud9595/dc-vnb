FROM golang:1.24-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/dc-vnb .

FROM postgres:17-alpine

WORKDIR /app
COPY --from=build /out/dc-vnb ./dc-vnb
COPY db/schema.sql ./db/schema.sql
COPY web ./web
COPY deploy/render-entrypoint.sh ./render-entrypoint.sh

ENV HTTP_ADDR=:10000
ENV FILE_STORAGE_ROOT=/tmp/data/files
EXPOSE 10000

CMD ["/bin/sh", "/app/render-entrypoint.sh"]
