FROM golang:1.24-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/main.go .
RUN CGO_ENABLED=0 go build -o /laufstats main.go

FROM alpine:3.20
WORKDIR /app/backend
COPY --from=build /laufstats ./laufstats
COPY frontend /app/frontend
EXPOSE 8081
CMD ["./laufstats"]
