FROM alpine:3.23.4

WORKDIR /app

COPY build/api-gateway build/api-gateway

ENTRYPOINT [ "/app/build/api-gateway" ]
