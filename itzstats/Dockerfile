FROM alpine:3.22 AS certificates
RUN apk add --no-cache ca-certificates
FROM scratch
COPY --from=certificates /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
LABEL io.hass.type="addon" io.hass.arch="aarch64" io.hass.version="0.6.19-ha-beta1"
ENV ITZSTATS_DATA=/data ITZSTATS_LISTEN=0.0.0.0:8099 TZ=Europe/Berlin
COPY --chmod=0755 itzstats-arm64 /itzstats
ENTRYPOINT ["/itzstats"]
