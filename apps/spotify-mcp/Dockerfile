# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.13-alpine
ARG VERSION

ENV \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PIP_NO_CACHE_DIR=1 \
    PIP_ROOT_USER_ACTION=ignore \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    HOME=/config

USER root

RUN \
    apk add --no-cache ca-certificates catatonit \
    && pip install "spotify-mcp-jamiew==${VERSION}" \
    && mkdir -p /config && chown nobody:nogroup /config

USER nobody:nogroup

WORKDIR /config
VOLUME ["/config"]

ENTRYPOINT ["/usr/bin/catatonit", "--", "spotify-mcp"]
