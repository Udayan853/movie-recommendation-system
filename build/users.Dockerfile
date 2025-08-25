FROM golang:1.25-alpine AS build_stage
WORKDIR /app

COPY . .
RUN go mod tidy 
RUN go build -o users services/users/cmd/main.go

FROM alpine:latest

COPY --from=build_stage /app/users .
CMD ["./users"]

