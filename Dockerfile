FROM golang:1.24.4
WORKDIR /app

# cache deps
COPY go.mod go.sum ./
RUN go mod download

# now copy the rest
COPY . .
EXPOSE 1030
CMD ["go","run","./cmd/forum"]
    