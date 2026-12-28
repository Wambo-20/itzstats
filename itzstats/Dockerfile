FROM scratch
LABEL io.hass.type="addon" io.hass.arch="aarch64" io.hass.version="0.6.18-ha-beta1"
ENV ITZSTATS_DATA=/data ITZSTATS_LISTEN=0.0.0.0:8099 TZ=Europe/Berlin
COPY --chmod=0755 itzstats-arm64 /itzstats
ENTRYPOINT ["/itzstats"]
