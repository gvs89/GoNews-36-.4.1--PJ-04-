FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN cd cmd/server && go build -o /app/gonews .

CMD ["/app/gonews"]