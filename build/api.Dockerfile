FROM golang:1.25-alpine AS build_stage
WORKDIR /app

COPY . .
RUN go mod tidy 
RUN go build -o api-gateway cmd/main.go

FROM alpine:latest

COPY --from=build_stage /app/api-gateway .
CMD ["./api-gateway"]
