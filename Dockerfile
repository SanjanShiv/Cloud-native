# Use official Go image
FROM docker.io/library/golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /cloud-core ./


# final image
FROM docker.io/library/golang:1.22-alpine
COPY --from=build /cloud-core /cloud-core
EXPOSE 8080
USER 1000:1000
ENTRYPOINT ["/cloud-core"]