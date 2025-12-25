FROM golang AS builder

RUN mkdir /build

COPY . /build/

WORKDIR /build

RUN CGO_ENABLED=0 GOOS=linux go build -o bin .

FROM golang

ENV API_HOST=""
ENV API_PORT=5000
ENV REDIS_HOST=""
ENV REDIS_PORT=6379
ENV REDIS_PASSWORD=""

RUN mkdir /api

WORKDIR /build

COPY --from=builder /build/bin /api/

WORKDIR /api

LABEL   Name="Rate Limiting Api"

#Run service
ENTRYPOINT ["./bin"]