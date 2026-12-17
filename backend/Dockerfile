FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server && CGO_ENABLED=0 go build -o /out/bootstrap ./cmd/bootstrap

FROM alpine:3.20
WORKDIR /app
RUN adduser -D -H app
COPY --from=build /out/server /out/bootstrap /usr/local/bin/
COPY migrations /app/migrations
USER app
EXPOSE 8080
CMD ["server"]
