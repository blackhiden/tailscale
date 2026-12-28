# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### New Features

- **JSON QR Code for Headscale**: The `--qr` flag now generates a JSON payload QR code when authenticating with headscale or custom control servers, enabling better mobile app integration. Tailscale server authentication continues to use URL-only QR codes for backward compatibility.
- **ANSI-Colored Half-Block QR Rendering**: `--qr-format=small` now renders compact half-block QR codes (`▀`, `▄`, `█`) with ANSI black-on-white colors so they scan reliably on both dark and light terminals. `--qr-format=large` uses doubled full blocks (`██`) and `--qr-format=ascii` remains the `#` fallback.

### Bug Fixes

- **Docker image runs the Tailscale client like the official image**: The final stage inherited `CMD ["/bin/sh"]` from the `alpine` base, so `docker run` opened (and immediately exited) a shell instead of running the client. It now sets `ENTRYPOINT ["/usr/local/bin/containerboot"]`, the same entrypoint `build_docker.sh`/mkctr gives the official `tailscale/tailscale` image, so `TS_STATE_DIR`, `TS_EXTRA_ARGS` (e.g. `--login-server=... --accept-dns=true --qr`), `TS_AUTHKEY`, `TS_USERSPACE`, … work as documented upstream. Use `docker run --entrypoint tailscale <image> ...` to run the CLI directly.
- **Docker image iptables unusable**: The final stage relinked `/usr/sbin/iptables` and `/usr/sbin/ip6tables` to the legacy binaries, but the `iptables-legacy` package was never installed, leaving dangling symlinks (`executable file not found`, tailscaled fell back to nftables). The package is now installed, matching `Dockerfile.base`.
- **QR `auto` format no longer falls back to `#` without a locale**: In minimal environments where `LANG`, `LC_ALL`, and `LC_CTYPE` are unset and `locale(1)` is unavailable (such as Alpine-based container images), `--qr-format=auto` now assumes UTF-8 and selects the ANSI half-block `small` format instead of `ascii`. Explicit `C`/`POSIX` locales still fall back to `ascii`.

### Technical Details

- JSON payload includes: `type`, `version`, `auth_id`, `server_url`
- The `expires_at` field is intentionally omitted as expiry data is not available at the CLI layer
- Automatic server type detection: JSON QR for headscale/custom, URL QR for Tailscale
- Backward compatible with existing mobile app implementations
- Implements FEAT-001 from ROADMAP.md
- `auto` QR format detection now accepts common UTF-8 locale spellings (such as `en_US.utf8`), honors `LC_ALL`/`LC_CTYPE`/`LANG` precedence, and assumes UTF-8 when no locale is configured
- QR module polarity now matches the requested rendering (dark modules as blocks, light modules as blanks) for all text formats

---

## Previous Versions

See git history for changes prior to this roadmap tracking.
