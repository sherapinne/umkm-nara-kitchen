
FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:3

RUN apk add --no-cache tzdata

WORKDIR /srv

COPY --from=build /app /app
COPY --from=build /src/templates ./templates

USER nobody

EXPOSE 8080

ENTRYPOINT ["/app"]
