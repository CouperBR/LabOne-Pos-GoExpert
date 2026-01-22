# syntax=docker/dockerfile:1

FROM golang:1.21 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server .

FROM gcr.io/distroless/static:nonroot
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
COPY --from=builder /server /server
CMD ["/server"]
