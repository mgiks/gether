FROM alpine:3.23.4

WORKDIR /app

COPY build/yt-service build/yt-service

ENTRYPOINT [ "/app/build/yt-service" ]
