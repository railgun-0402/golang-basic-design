FROM golang:1.23-alpine as dev

ENV ROOT=/go/src/app
ENV CGO_ENABLED 0

RUN apk update && apk add git make
RUN mkdir -p /go/src/

WORKDIR /go/src

COPY . ./server

ENV DEV_ROOT=/go/src/server
WORKDIR ${DEV_ROOT}

RUN go mod download
CMD ["go", "run", "main.go"]
