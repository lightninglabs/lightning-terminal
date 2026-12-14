# Start with a NodeJS base image that also contains yarn.
FROM node:22.23.5-bookworm@sha256:7c400d78797d8cbe3f6bb21d2227b86af4cd24b0014cc9f62ff989cc16de988e as nodejsbuilder

RUN apt-get update && apt-get install -y git

ENV HOME=/tmp

RUN mkdir /build

WORKDIR /build

CMD ["/bin/bash", "-c", "chown $(id -u):$(id -g) /build && cd app && rm -rf node_modules && yarn cache clean && yarn install && yarn build"]
