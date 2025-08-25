FROM golang:1.25-alpine AS build_stage
WORKDIR /app

COPY . .
RUN go mod tidy 
RUN go build -o movies services/movies/cmd/main.go

FROM alpine:latest

COPY --from=build_stage /app/movies .
CMD ["./movies"]
