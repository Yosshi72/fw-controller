# Build the manager binary
FROM ubuntu:22.04
ARG TARGETOS
ARG TARGETARCH

RUN ["apt-get", "update"]
RUN ["apt-get", "install", "-y", "wget"]
RUN ["apt-get", "install", "-y", "curl"]


WORKDIR /workspace

# Keep the build toolchain on the security-patched Go version in go.mod.
RUN wget -O go.tar.gz https://dl.google.com/go/go1.26.12.linux-amd64.tar.gz \
    && echo "625e6b3f7170876645a980a9c5813c1bba8b3182ba2d06f002b8dcbb599b9f1f  go.tar.gz" | sha256sum -c - \
    && tar -C /usr/local -xzf go.tar.gz \
    && rm go.tar.gz
ENV PATH=/usr/local/go/bin:$PATH
ENV GOTOOLCHAIN=local

# Install kubectl
RUN ["curl", "-LO", "https://storage.googleapis.com/kubernetes-release/release/v1.27.3/bin/linux/amd64/kubectl"]
RUN ["chmod", "+x", "./kubectl"]
RUN ["mv", "./kubectl", "/usr/local/bin/kubectl"]

# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
RUN go mod download

# Copy the go source
COPY fw/ /etc/nftables/
COPY cmd/ cmd/
COPY api/ api/
COPY internal/controller/ internal/controller/
COPY pkg/ pkg/

# Build
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build -mod=readonly -a -o manager ./cmd

CMD ["./manager"]
# Use distroless as minimal base image to package the manager binary
# Refer to https://github.com/GoogleContainerTools/distroless for more details
# FROM gcr.io/distroless/static:nonroot
# WORKDIR /
# COPY --from=builder /usr/local/bin/kubectl /usr/local/bin/kubectl
# USER 65532:65532

# ENTRYPOINT ["/manager"]
