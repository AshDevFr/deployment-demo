####################
### Build Go app ###
####################
FROM golang:1.24-alpine AS app

RUN apk update && \
  apk upgrade --no-cache && \
  apk add --no-cache build-base

RUN mkdir /app
COPY go.mod go.sum /app/
WORKDIR /app

RUN go mod download

COPY internal /app/internal
COPY templates /app/templates
COPY *.go /app/
COPY Makefile /app/

ARG VERSION
ARG COMMIT_SHA
ARG BUILD_ENV

RUN make build

#####################
### Release image ###
#####################
FROM alpine
RUN apk update && \
  apk upgrade --no-cache
RUN mkdir /app
COPY --from=app /app/deployment-demo /app/deployment-demo
WORKDIR /app

CMD ["./deployment-demo"]
