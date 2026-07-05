FROM alpine:3.23.4

WORKDIR /app

COPY build/auth-service build/auth-service

ENTRYPOINT [ "/app/build/auth-service" ]
