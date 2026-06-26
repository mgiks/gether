FROM alpine:3.23.4

WORKDIR /app

COPY build/room-service build/room-service

ENTRYPOINT [ "/app/build/room-service" ]
