FROM alpine:3.23.4

WORKDIR /app

COPY build/email-service build/email-service

ENTRYPOINT [ "/app/build/email-service" ]
