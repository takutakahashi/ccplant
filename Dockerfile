FROM gcr.io/distroless/static-debian12:nonroot

COPY agentapi-proxy /usr/local/bin/agentapi-proxy

ENTRYPOINT ["/usr/local/bin/agentapi-proxy"]
CMD ["client", "--help"]
