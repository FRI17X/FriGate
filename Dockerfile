FROM node:22-alpine AS ui
WORKDIR /web
COPY web/package.json web/pnpm-lock.yaml ./
RUN npm install -g pnpm@10.28.2 && pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.24-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY --from=ui /web/dist ./web/dist
RUN CGO_ENABLED=0 go test ./... && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /frigate .

FROM alpine:3.22
WORKDIR /app
RUN mkdir data && chown 10001:10001 data
COPY --from=build /frigate ./
USER 10001:10001
ENV FRIGATE_CONTAINER=1
EXPOSE 17817
ENTRYPOINT ["./frigate"]
