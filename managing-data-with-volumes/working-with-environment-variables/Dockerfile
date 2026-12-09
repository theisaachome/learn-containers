FROM golang:alpine
LABEL authors="isaac"

WORKDIR /app

COPY main.go .

RUN go build -o server main.go



# Docker argument
ARG DEFAULT_PORT=9090

# use the argument
ENV PORT=$DEFAULT_PORT

EXPOSE $PORT

CMD ["./server"]



