FROM golang:1.24-alpine

WORKDIR /api

# install inotify-tools for live reload
RUN apk add --no-cache bash inotify-tools

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# make dev script executable
RUN chmod +x dev-run.sh

EXPOSE 8080

CMD ["./dev-run.sh"]
