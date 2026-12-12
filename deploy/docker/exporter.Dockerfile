# syntax=docker/dockerfile:1
FROM python:3.13-slim
COPY --from=ghcr.io/astral-sh/uv:0.13 /uv /usr/local/bin/uv
WORKDIR /opt/sfs
COPY spec/ /opt/sfs/spec/
COPY python/ /opt/sfs/python/
RUN uv pip install --system --no-cache /opt/sfs/python jsonschema
USER 1000:1000
ENTRYPOINT ["sop-fiber-sensing"]
