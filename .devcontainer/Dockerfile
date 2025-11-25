FROM qmcgaw/godevcontainer

# Install required system packages including shadow (which contains chsh)
RUN apk add --no-cache \
    shadow \
    bash \
    curl \
    git \
    make

# Set bash as the default shell for root user
RUN chsh -s /bin/bash root

# Install the official TinyGo feature (includes binary + all WASI/wasm targets)
RUN curl -fsSL https://raw.githubusercontent.com/devcontainers/features/main/src/tinygo/install.sh | bash

# Set bash as default shell in the container
ENV SHELL=/bin/bash
