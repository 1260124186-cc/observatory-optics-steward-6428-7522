FROM golang:1.26.2
WORKDIR /app
COPY . .
RUN go build ./...
EXPOSE 8080
CMD ["go", "run", "./cmd/observatory-server", "--addr", ":8080"]
