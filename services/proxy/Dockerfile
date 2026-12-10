FROM golang:1.25.6 AS build

# NOTE: The working directory is assumed to be the monorepo root!

COPY . /go/src/github.com/yourheropaul/proxy-demo
WORKDIR /go/src/github.com/yourheropaul/proxy-demo

RUN DIST_DIR=/bin/ PROXY_BINARY=proxy make proxy-build

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
	ca-certificates \
	curl \
	gnupg \
	netbase \
	sq \
	wget  \
	git && \
	rm -rf /var/lib/apt/lists/*

COPY --from=build /bin/proxy /bin/proxy
ENTRYPOINT ["/bin/proxy"]
