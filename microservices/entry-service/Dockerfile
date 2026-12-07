FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-w -s" -o /out/entry-service .

FROM scratch
COPY --from=builder /out/entry-service /entry-service
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/entry-service"]
