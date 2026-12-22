# syntax=docker/dockerfile:1
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/go-chat-app ./cmd/app

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/go-chat-app /go-chat-app
EXPOSE 8080
ENTRYPOINT ["/go-chat-app"]
