FROM registry.cn-hongkong.aliyuncs.com/bc-public/alpine:latest

COPY bin/action /app/app
COPY configs /data/conf
COPY static /data/static

ENV LANGUAGE_PATH=/data/static/language.json
ENV GOLANG_PROTOBUF_REGISTRATION_CONFLICT=warn

WORKDIR /app

EXPOSE 80
EXPOSE 81
VOLUME /data/conf

CMD ["./app", "-conf", "/data/conf"]