FROM alpine:3.23
RUN apk add --no-cache ca-certificates
COPY mini-airbnb /usr/local/bin/mini-airbnb
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/mini-airbnb"]
