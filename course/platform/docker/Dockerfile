# syntax=docker/dockerfile:1.19
# A toolbox image for work on Kubernetes clusters and on the course's code:
#   cluster tools   kubectl, oc (OpenShift), az (Azure), argocd (Argo CD), istioctl (Istio)
#   languages       Python (managed by uv), Go, Rust
#   coding agents   claude (Claude Code), pi (pi-go)
#   fast CLI tools  rg (ripgrep), fd, fzf, bat, jq, yq, tree
#   other           gh (GitHub CLI), curl, wget, git
#
# Build (from course/platform):
#   docker build -t platform-tools:dev docker
#   docker buildx build --platform linux/amd64,linux/arm64 -t <registry>/platform-tools:<tag> --push docker
# Run against the cluster in your kubeconfig:
#   docker run --rm -it -v "$HOME/.kube:/home/tools/.kube:ro" platform-tools:dev kubectl get nodes
#
# Every version below is exact and every download is checked against a SHA-256, per architecture.
# kubectl, argocd, Go and pi follow the course pins (platform-lock.json and AGENTS.md). To change a
# version, change the version and both checksums together.

FROM debian:13-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0 AS base

# ---- downloads: one stage, so the archives stay out of the final image ----
FROM base AS downloads
ARG TARGETARCH
SHELL ["/bin/bash", "-euo", "pipefail", "-c"]
RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates xz-utils && rm -rf /var/lib/apt/lists/*
WORKDIR /out

# fetch <url> <sha256 for amd64> <sha256 for arm64> <file>: download and verify, or stop the build.
RUN cat > /usr/local/bin/fetch <<'EOF' && chmod +x /usr/local/bin/fetch
#!/bin/bash
set -euo pipefail
url="$1"; amd64="$2"; arm64="$3"; file="$4"
case "$TARGETARCH" in
  amd64) sum="$amd64" ;;
  arm64) sum="$arm64" ;;
  *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;;
esac
curl -fsSL --retry 3 -o "$file" "$url"
echo "$sum  $file" | sha256sum -c -
EOF
# Some projects name the architecture x86_64 / aarch64.
RUN case "$TARGETARCH" in amd64) echo x86_64 ;; arm64) echo aarch64 ;; esac > /tmp/uname-arch && mkdir bin

# kubectl: the version of the kind node in platform-lock.json.
ARG KUBECTL_VERSION=v1.37.0
RUN fetch "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${TARGETARCH}/kubectl" \
      6129359f4e1f3848a5572ccb0b26cf28b8ca08cef38c95a765b2f64a2c961a2f \
      922df28df248cc00a9e025f947704f1d1482de64ece54cfe57e61f19eaf1eef3 \
      bin/kubectl

# argocd: argocd.version in platform-lock.json.
ARG ARGOCD_VERSION=v3.6.4
RUN fetch "https://github.com/argoproj/argo-cd/releases/download/${ARGOCD_VERSION}/argocd-linux-${TARGETARCH}" \
      918edd91b3e2d5444fc0c682336707cf3fd9eca73bb80a95b890a46494ebef7c \
      805dc42b103d5cd5d065d7740d106c04a0bc1f29b14b3413236068a6107ee7fb \
      bin/argocd

# istioctl.
ARG ISTIO_VERSION=1.32.1
RUN fetch "https://github.com/istio/istio/releases/download/${ISTIO_VERSION}/istioctl-${ISTIO_VERSION}-linux-${TARGETARCH}.tar.gz" \
      a658dc3b11cfcf765f4c7511a4be6783330825d19c16c2d518cdba6d7d9575ad \
      9c11f8c9a162582ad7c1216949e20e56fb6467e9a7b627e0f36dafbd63f59cd0 \
      istioctl.tar.gz && tar -xzf istioctl.tar.gz -C bin istioctl && rm istioctl.tar.gz

# oc, the OpenShift client (the RHEL 9 build; it needs glibc, which Debian has).
# The archive also holds a kubectl; only oc is taken.
ARG OC_VERSION=5.0.4
RUN fetch "https://mirror.openshift.com/pub/openshift-v4/clients/ocp/${OC_VERSION}/openshift-client-linux-${TARGETARCH}-rhel9-${OC_VERSION}.tar.gz" \
      97d407fa1b33525ad80eff29e366374e19536f26c6f5e1e66dc52d32929dbf4c \
      418472ec89b76f6dbad4c688d525ef4344f273c4ae939bc086d3a1dd37d2f93d \
      oc.tar.gz && tar -xzf oc.tar.gz -C bin oc && rm oc.tar.gz

# gh, the GitHub CLI.
ARG GH_VERSION=2.107.0
RUN fetch "https://github.com/cli/cli/releases/download/v${GH_VERSION}/gh_${GH_VERSION}_linux_${TARGETARCH}.tar.gz" \
      3ff57ee1d323cf8ccb836f8fa4e59b9490aec0ebf596478e90f2ddd796bbb270 \
      2aa49071b5cc4665ae6f3af7d513f874fa9a648daf0aa4107f0630444ffbca1f \
      gh.tar.gz && tar -xzf gh.tar.gz --strip-components=2 -C bin "gh_${GH_VERSION}_linux_${TARGETARCH}/bin/gh" && rm gh.tar.gz

# pi, the pi-go coding agent: harnesses.piGo.version in platform-lock.json. This is the binary that
# pi-go's scripts/install.sh installs, taken at a fixed release instead of "the newest one".
ARG PI_GO_VERSION=0.4.8
RUN fetch "https://github.com/dimetron/pi-go/releases/download/v${PI_GO_VERSION}/pi-go_${PI_GO_VERSION}_linux_${TARGETARCH}.tar.gz" \
      7698969f9c761b465012b34d938e5089d5419ef759d782cf71c928baa9b526c6 \
      44d825ba09d66332aabc9154f12e55831e8097935795afcd5738c81c9ba21732 \
      pi.tar.gz && tar -xzf pi.tar.gz -C bin pi && rm pi.tar.gz

# claude, the Claude Code CLI: the native binary of the "stable" channel as of 2026-12-11. The checksums
# are the ones in <base>/<version>/manifest.json, which is what the official install.sh verifies too.
ARG CLAUDE_CODE_VERSION=2.1.332
RUN case "$TARGETARCH" in amd64) p=linux-x64 ;; arm64) p=linux-arm64 ;; esac; \
    fetch "https://downloads.claude.ai/claude-code-releases/${CLAUDE_CODE_VERSION}/${p}/claude" \
      a2df1f41bb00250992926420d0063f89b127cb81abdd284dbefb80c50ff1d026 \
      50c305fcb8912851ce774429131d94ed6f84edbe3d8d0ed7a59dade5d893acc0 \
      bin/claude

# yq, jq for YAML.
ARG YQ_VERSION=v4.54.3
RUN fetch "https://github.com/mikefarah/yq/releases/download/${YQ_VERSION}/yq_linux_${TARGETARCH}" \
      129534601871538efe0ba4c5e62a34fb1d5f469bcb975c4fddeb467d82974973 \
      89f69310b61b68d1245065a1241d1fc843f7a36cd6103ffd77ad987613bd1b67 \
      bin/yq

# uv, which installs and runs Python.
ARG UV_VERSION=0.13.14
RUN a="$(cat /tmp/uname-arch)"; fetch "https://github.com/astral-sh/uv/releases/download/${UV_VERSION}/uv-${a}-unknown-linux-gnu.tar.gz" \
      7102a7a85acbd33cd847451ead0b1e955ce28029e17ddb6bcc2bbc35f8fa2595 \
      491d65a789c851fd4c05d7bcd053086bcfd0c949f4bacf80dff267da2d2b16bc \
      uv.tar.gz && tar -xzf uv.tar.gz --strip-components=1 -C bin "uv-${a}-unknown-linux-gnu/uv" "uv-${a}-unknown-linux-gnu/uvx" && rm uv.tar.gz
RUN chmod 0755 bin/*

# Go: the course pin for its own code.
ARG GO_VERSION=1.27.5
RUN fetch "https://go.dev/dl/go${GO_VERSION}.linux-${TARGETARCH}.tar.gz" \
      174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91 \
      6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb \
      go.tar.gz && mkdir -p /opt && tar -xzf go.tar.gz -C /opt && rm go.tar.gz

# Rust: the compiler, cargo, the standard library, rustfmt and clippy (no documentation).
ARG RUST_VERSION=1.100.1
RUN a="$(cat /tmp/uname-arch)"; fetch "https://static.rust-lang.org/dist/rust-${RUST_VERSION}-${a}-unknown-linux-gnu.tar.xz" \
      cf0d1dc00dbccc0bc63ec0bdb3da8bafe3e969cb3fbfa36dc5e6205467a50fea \
      480fe52727ce7372f0b2597c24e462bb3f25d1dc534a05c3e003cf7254e69153 \
      rust.tar.xz \
 && mkdir rust-src && tar -xJf rust.tar.xz --strip-components=1 -C rust-src && rm rust.tar.xz \
 && ./rust-src/install.sh --prefix=/opt/rust --disable-ldconfig \
      --components="rustc,cargo,rust-std-${a}-unknown-linux-gnu,rustfmt-preview,clippy-preview" \
 && rm -rf rust-src

# ---- Python and az, both through uv ----
# uv downloads a standalone Python (the newest 3.13 patch this uv version knows) and installs the
# Azure CLI as a uv tool in its own environment. The version of azure-cli is exact; the packages it
# depends on are resolved at build time.
FROM base AS python
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=downloads /out/bin/uv /usr/local/bin/uv
ARG PYTHON_VERSION=3.13
ARG AZURE_CLI_VERSION=2.94.1
ENV UV_PYTHON_INSTALL_DIR=/opt/python \
    UV_TOOL_DIR=/opt/uv-tools \
    UV_TOOL_BIN_DIR=/opt/uv-tools/bin \
    UV_NO_CACHE=1
RUN uv python install "${PYTHON_VERSION}" \
 && uv tool install --python "${PYTHON_VERSION}" "azure-cli==${AZURE_CLI_VERSION}" \
 && mkdir -p /opt/python/bin \
 && ln -s "$(uv python find "${PYTHON_VERSION}")" /opt/python/bin/python3 \
 && ln -s python3 /opt/python/bin/python \
 && find /opt/uv-tools /opt/python -name '__pycache__' -prune -exec rm -rf {} +

# ---- the image ----
FROM base
# gcc, libc6-dev and make: Rust needs a linker, and Go needs a C compiler for cgo.
# ripgrep, fd, fzf, bat and tree are the fast search and read tools a coding agent reaches for; they come
# from Debian at the versions of this base image. Debian names two of them fdfind and batcat: the links
# give them their usual names.
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      bash ca-certificates curl wget git jq less openssh-client unzip xz-utils gcc libc6-dev make pkg-config \
      ripgrep fd-find fzf bat tree \
 && rm -rf /var/lib/apt/lists/* \
 && ln -s /usr/bin/fdfind /usr/local/bin/fd \
 && ln -s /usr/bin/batcat /usr/local/bin/bat
COPY --from=downloads /out/bin/ /usr/local/bin/
COPY --from=downloads /opt/go /opt/go
COPY --from=downloads /opt/rust /opt/rust
COPY --from=python /opt/python /opt/python
COPY --from=python /opt/uv-tools /opt/uv-tools

# Not root: the tools read a kubeconfig and cloud logins from the home directory, nothing else.
RUN useradd --create-home --uid 10001 --shell /bin/bash tools
USER 10001
WORKDIR /home/tools
# claude is at a fixed version in a directory the user cannot write, so its self-update is off.
# uv keeps using the Python under /opt/python; what the user installs (go install, cargo install,
# uv tool install) lands in the home directory.
ENV PATH=/home/tools/.local/bin:/home/tools/go/bin:/home/tools/.cargo/bin:/opt/go/bin:/opt/rust/bin:/opt/python/bin:/opt/uv-tools/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    UV_PYTHON_INSTALL_DIR=/opt/python \
    UV_PYTHON_PREFERENCE=only-managed \
    GOTOOLCHAIN=local \
    AZURE_CORE_COLLECT_TELEMETRY=false \
    DISABLE_AUTOUPDATER=1
CMD ["bash"]
