FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-w -s" -o /out/like-service .

FROM scratch
COPY --from=builder /out/like-service /like-service
USER 65532:65532
EXPOSE 8082
ENTRYPOINT ["/like-service"]
