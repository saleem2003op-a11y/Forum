FROM golang:1.24.4

WORKDIR /app

COPY . .

EXPOSE 1001

CMD ["go","run","."]