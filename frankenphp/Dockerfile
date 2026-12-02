ARG PHP_VERSION=8.3

# ---------------------------------------------------------------------------
# crowdsec-builder: recompiles the FrankenPHP binary with the CrowdSec bouncer
# Caddy modules. Only used by the "frankenphp-crowdsec" target; BuildKit skips
# this stage when building the default "frankenphp" image.
#
# It reuses the upstream builder image (same FrankenPHP/PHP release as the
# runtime image below) and the upstream build flags, so the binary keeps every
# module of the official build and only gains the CrowdSec ones.
# ---------------------------------------------------------------------------
FROM dunglas/frankenphp:1-builder-php${PHP_VERSION}-alpine AS crowdsec-builder

# Pinned for reproducible builds; bump deliberately (see AGENTS.md).
ARG CADDY_CROWDSEC_BOUNCER_VERSION=v0.15.1

SHELL ["/bin/ash", "-eo", "pipefail", "-c"]

WORKDIR /go/src/app/caddy/frankenphp

COPY frankenphp/crowdsec/plugins.go ./crowdsec_plugins.go

# Same flags as the upstream alpine build (stack size for musl, version string,
# binary name and Server header). The Caddy version must not change when the
# bouncer is added: the build fails if dependency resolution bumps it.
RUN set -eux; \
    caddy_before="$(../../go.sh list -m -f '{{.Version}}' github.com/caddyserver/caddy/v2)"; \
    ../../go.sh get \
        "github.com/hslatman/caddy-crowdsec-bouncer/crowdsec@${CADDY_CROWDSEC_BOUNCER_VERSION}" \
        "github.com/hslatman/caddy-crowdsec-bouncer/http@${CADDY_CROWDSEC_BOUNCER_VERSION}" \
        "github.com/hslatman/caddy-crowdsec-bouncer/appsec@${CADDY_CROWDSEC_BOUNCER_VERSION}"; \
    caddy_after="$(../../go.sh list -m -f '{{.Version}}' github.com/caddyserver/caddy/v2)"; \
    if [ "$caddy_before" != "$caddy_after" ]; then \
        echo "Caddy version changed from ${caddy_before} to ${caddy_after}" >&2; \
        exit 1; \
    fi; \
    custom_version="$(frankenphp version | sed 's/ Caddy .*/ Caddy/')"; \
    GOBIN=/tmp/crowdsec-bin ../../go.sh install -ldflags "-w -s -extldflags '-Wl,-z,stack-size=0x80000' -X 'github.com/caddyserver/caddy/v2.CustomVersion=${custom_version}' -X 'github.com/caddyserver/caddy/v2.CustomBinaryName=frankenphp' -X 'github.com/caddyserver/caddy/v2/modules/caddyhttp.ServerHeader=FrankenPHP Caddy'"; \
    /tmp/crowdsec-bin/frankenphp version; \
    /tmp/crowdsec-bin/frankenphp list-modules | grep -qx 'http.handlers.crowdsec'

# ---------------------------------------------------------------------------
# frankenphp: the default image (PHP + FrankenPHP + OpenTelemetry + gRPC).
# ---------------------------------------------------------------------------
FROM dunglas/frankenphp:1-php${PHP_VERSION}-alpine AS frankenphp

LABEL maintainer="LR Consultoria <devops@lrconsultoria.com.br>"
LABEL description="PHP ${PHP_VERSION} FrankenPHP Alpine with OpenTelemetry for modern web applications"

# Pinned so builds are reproducible; the extension installer compiles opentelemetry + grpc.
ARG INSTALL_PHP_EXTENSIONS_VERSION=2.12.0

# Patch the inherited Alpine base (Trivy CVE remediation) and install the
# required extensions in a single layer.
RUN apk upgrade --no-cache \
    && apk add --no-cache curl bash \
    && curl -sSLf -o /usr/local/bin/install-php-extensions \
        "https://github.com/mlocati/docker-php-extension-installer/releases/download/${INSTALL_PHP_EXTENSIONS_VERSION}/install-php-extensions" \
    && chmod +x /usr/local/bin/install-php-extensions \
    && install-php-extensions opentelemetry grpc \
    && rm -rf /var/cache/apk/* /tmp/*

# Copy PHP configuration
COPY configs/php-franken.ini /usr/local/etc/php/conf.d/
# /etc/frankenphp/Caddyfile is the default config path of the upstream image.
COPY configs/Caddyfile /etc/frankenphp/Caddyfile
COPY configs/entrypoint.sh /usr/local/bin/

# Set working directory
WORKDIR /var/www

# Modify existing www-data user to use UID/GID 1000
RUN (deluser www-data 2>/dev/null || true) && (delgroup www-data 2>/dev/null || true) \
    && addgroup -g 1000 www-data \
    && adduser -u 1000 -G www-data -s /bin/sh -D www-data

# Set proper permissions
RUN chown -R www-data:www-data /var/www \
    && chmod +x /usr/local/bin/entrypoint.sh

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost/health || exit 1

# Expose ports
EXPOSE 80 443 443/udp

# The entrypoint simply execs the CMD, so define a complete command here.
# Without it the inherited CMD (["--config", ...]) would be exec'd as a binary.
CMD ["frankenphp", "run", "--config", "/etc/frankenphp/Caddyfile", "--adapter", "caddyfile"]

# Set entrypoint
ENTRYPOINT ["entrypoint.sh"]

# ---------------------------------------------------------------------------
# frankenphp-crowdsec: everything from "frankenphp" plus the CrowdSec bouncer
# (crowdsec app, "crowdsec" and "appsec" HTTP handlers). The modules stay
# inactive until a Caddyfile configures them.
# ---------------------------------------------------------------------------
FROM frankenphp AS frankenphp-crowdsec

SHELL ["/bin/ash", "-eo", "pipefail", "-c"]

LABEL description="PHP ${PHP_VERSION} FrankenPHP Alpine with OpenTelemetry and the CrowdSec bouncer"

COPY --from=crowdsec-builder /tmp/crowdsec-bin/frankenphp /usr/local/bin/frankenphp.crowdsec

# Guard against a builder/runtime mismatch (floating "1-" tags): the new binary
# must report the same FrankenPHP, PHP and Caddy versions and keep every module
# of the official binary before it replaces it.
RUN set -eux; \
    stock_version="$(frankenphp version | awk '{print $1, $2, $3, $4, $5, $6}')"; \
    new_version="$(frankenphp.crowdsec version | awk '{print $1, $2, $3, $4, $5, $6}')"; \
    if [ "$stock_version" != "$new_version" ]; then \
        echo "Version mismatch: '${stock_version}' vs '${new_version}'" >&2; \
        exit 1; \
    fi; \
    frankenphp list-modules | grep -E '^[a-z0-9_.]+$' | sort > /tmp/stock-modules; \
    frankenphp.crowdsec list-modules | grep -E '^[a-z0-9_.]+$' | sort > /tmp/new-modules; \
    missing="$(comm -23 /tmp/stock-modules /tmp/new-modules)"; \
    if [ -n "$missing" ]; then \
        echo "Modules missing from the CrowdSec build: ${missing}" >&2; \
        exit 1; \
    fi; \
    for module in crowdsec http.handlers.crowdsec http.handlers.appsec; do \
        grep -qx "$module" /tmp/new-modules; \
    done; \
    mv /usr/local/bin/frankenphp.crowdsec /usr/local/bin/frankenphp; \
    setcap cap_net_bind_service=+ep /usr/local/bin/frankenphp; \
    rm -f /tmp/stock-modules /tmp/new-modules; \
    frankenphp version

# ---------------------------------------------------------------------------
# Default target: building without --target keeps producing the plain
# "frankenphp" image, exactly as before this file gained extra stages.
# ---------------------------------------------------------------------------
FROM frankenphp
