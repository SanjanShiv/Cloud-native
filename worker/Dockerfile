FROM docker.io/library/golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /worker .

FROM alpine:3.18
COPY --from=build /worker /worker
EXPOSE 8080
USER 1000:1000
ENTRYPOINT ["/worker"]
