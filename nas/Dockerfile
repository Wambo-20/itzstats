FROM alpine:3.22 AS certificates
RUN apk add --no-cache ca-certificates
FROM scratch
COPY --from=certificates /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
LABEL org.opencontainers.image.title="itzStats NAS" org.opencontainers.image.source="https://github.com/Wambo-20/itzstats" org.opencontainers.image.version="0.6.20-beta1"
ENV ITZSTATS_DATA=/data ITZSTATS_LISTEN=0.0.0.0:8765 TZ=Europe/Berlin
COPY --chmod=0755 itzstats-amd64 /itzstats
COPY LICENSES.txt /LICENSES.txt
COPY THIRD-PARTY.md /THIRD-PARTY.md
VOLUME ["/data"]
EXPOSE 8765/tcp 8766/tcp
ENTRYPOINT ["/itzstats"]
