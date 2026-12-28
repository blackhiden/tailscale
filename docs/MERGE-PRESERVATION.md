# Merge Preservation: FEAT-001 CLI Headscale Registration QR Code

**Feature:** CLI Headscale Registration QR Code with JSON Payload (FEAT-001)  
**Last Updated:** 2026-10-17  
**Status:** Implemented and merged into `dev` / `main` (shipped in `v1.105.1`)

This document records what FEAT-001 changes must survive upstream merges,
how the feature behaves today, and how to verify that a merge has not
silently dropped or altered it.

---

## 1. Purpose

Tailscale forks that track `upstream/main` regularly merge upstream
changes into `dev`. FEAT-001 is a local feature, so any upstream merge
touching `cmd/tailscale/cli/up.go` or `docs/cli.md` can conflict with or
overwrite it. This document is the preservation contract for that feature.

Source material:

- `FEAT-001-COMPLETION-REPORT.md` — implementation completion report
- `ROADMAP.md` — FEAT-001 requirements and task breakdown
- `AGENT_INSTRUCTIONS.md` — parallel implementation plan and interfaces
- `cmd/tailscale/cli/qr.go`, `cmd/tailscale/cli/qr_test.go` — implementation and tests

---

## 2. Feature Summary

The `--qr` flag of `tailscale up` / `tailscale login` displays a QR code
for the authentication URL. FEAT-001 extends it so that:

- **Tailscale servers** (`login.tailscale.com`) continue to display the
  URL-only QR code (backward compatible).
- **Headscale / custom control servers** with a device registration URL
  display a **JSON payload** QR code obtained from the control server.
- **OAuth/OIDC flows** and unknown URL formats keep the URL QR code.

The flag surface is unchanged: the existing `--qr` flag is extended, no
new flag was introduced. `--qr-format` (`auto`, `ascii`, `large`,
`small`) selects the terminal rendering format.

---

## 3. Current Behavior (Authoritative)

The implementation was refactored in commit `b9cf75d3b` ("refactor(qr):
fetch QR payload from headscale API instead of constructing locally").
The CLI no longer builds the JSON payload itself; it asks the control
server for it.

### Detection

1. `isHeadscaleOrCustomServer(authURL)` — returns `true` when the URL
   does **not** contain `login.tailscale.com`.
2. `isRegistrationURL(authURL)` — returns `true` for paths containing
   `/register`; returns `false` for `/oauth`, `/oidc`, `/authorize`,
   `/a/`, and any undetermined format (safe fallback to URL QR).

### Flow (`cmd/tailscale/cli/up.go`)

When `--qr` is set, QR code support is compiled in
(`buildfeatures.HasQRCodes`), and the URL is a headscale/custom
registration URL:

1. `buildRegistrationQR(authURL)` parses the URL into
   `server_url` (`scheme://host`) and `auth_id` (last path component).
2. It issues `GET <server_url>/api/v1/registration/qr/<auth_id>` with a
   5-second timeout.
3. Response handling:

| Server response | QR content displayed |
|---|---|
| `200 OK` with valid JSON | JSON payload returned by the server |
| `404 Not Found` / `405 Method Not Allowed` | QR skipped (URL text still printed) |
| Other non-200 status, network error, invalid JSON | Falls back to URL QR |
| Tailscale server, OAuth/OIDC, unknown URL format | URL QR (backward compatible) |

### JSON Payload Specification

Servers implementing the endpoint return:

```json
{
  "type": "headscale-registration",
  "version": "1",
  "auth_id": "hskey-authreq-<id>",
  "server_url": "https://<control-server-url>"
}
```

`expires_at` is intentionally omitted: expiry data is not available at
the CLI layer (`ipn.Notify.BrowseToURL` is only `*string`).

> **Discrepancy note:** `FEAT-001-COMPLETION-REPORT.md` describes the
> original design where the CLI constructed the JSON payload locally
> (commit `80eea4c70`). Commit `b9cf75d3b` superseded that with the
> API-fetch design above. The code and `docs/cli.md` reflect the
> API-fetch design; this document follows the code.

---

## 4. Protected Surface (Must Survive Merges)

### Files

| File | Role | Preservation requirement |
|---|---|---|
| `cmd/tailscale/cli/qr.go` | New file: `buildRegistrationQR`, `parseAuthURL`, `isHeadscaleOrCustomServer`, `isRegistrationURL` | Must exist unchanged in behavior |
| `cmd/tailscale/cli/qr_test.go` | Unit tests for the helpers | Must exist and pass |
| `cmd/tailscale/cli/up.go` | Flag help text, `upArgs.qr`/`upArgs.qrFormat`, QR display branch, flag completion list | Must retain the QR display branch and help text |
| `docs/cli.md` | "QR Code Authentication" section | Must retain the JSON QR documentation |

### Key integration points in `cmd/tailscale/cli/up.go`

- Flag definition: `upf.BoolVar(&upArgs.qr, "qr", ...)` and
  `upf.StringVar(&upArgs.qrFormat, "qr-format", ...)`
- `upArgs` fields: `qr bool`, `qrFormat string`
- QR display block inside the `BrowseToURL` handler: detection →
  `buildRegistrationQR` → fallback/skip logic → `qrcodes.Fprintln`
- Flag-name list used for completion/handling that includes `"qr"` and
  `"qr-format"`

### Behavior invariants

- Tailscale control server URLs **always** produce URL QR codes.
- OAuth/OIDC URLs **always** produce URL QR codes.
- A failing or unsupported headscale QR API **never** prevents the
  authentication URL from being printed.
- The JSON payload shape (field names `type`, `version`, `auth_id`,
  `server_url`) must not change without updating mobile clients and
  `docs/cli.md`.
- `expires_at` remains optional/omitted at the CLI layer.

---

## 5. Provenance

| Commit | Description |
|---|---|
| `80eea4c70` | cli: add JSON QR code support for headscale/custom servers (worktree `feature/qr-json-implementation`) |
| `5028c0b20` | cli: add tests for JSON QR code generation (worktree `feature/qr-json-tests`) |
| `f20af60df` | docs: document JSON QR code for headscale/custom servers (worktree `feature/qr-json-docs`) |
| `4a88c4976` | cli: add comprehensive tests for JSON QR code generation |
| `b9cf75d3b` | refactor(qr): fetch QR payload from headscale API instead of constructing locally |
| `776c08266` | Merge tag `1.105.1` into `dev` (feature preserved through release) |

The original feature branches/worktrees were merged into `dev`; the
feature has since been carried through the `v1.105.1` release.

---

## 6. Merge Verification Procedure

Run after every upstream merge into `dev`:

```bash
cd /home/denny/Project/tailscale-project/tailscale

# 1. Protected files and symbols still present
git grep -n 'buildRegistrationQR\|parseAuthURL\|isHeadscaleOrCustomServer\|isRegistrationURL' -- cmd/tailscale/cli/

# 2. QR flag help text still mentions JSON format
git grep -n 'JSON format for headscale/custom servers' -- cmd/tailscale/cli/up.go

# 3. CLI docs section still present
git grep -n 'headscale-registration' -- docs/cli.md

# 4. Tests
./tool/go test ./cmd/tailscale/cli -run 'TestParseAuthURL|TestBuildRegistrationQR|TestIsHeadscaleOrCustomServer' -v

# 5. Build and broader checks
./tool/go build ./cmd/tailscale
./tool/go test ./cmd/tailscale/cli/...
make check && make vet && make lint
```

If any grep returns nothing, the merge dropped part of the feature and
must be repaired before committing the merge.

---

## 7. Conflict Resolution Guidance

- **`cmd/tailscale/cli/up.go` conflicts:** keep upstream changes to the
  surrounding `up` logic and re-apply the QR display branch (detection →
  `buildRegistrationQR` → fallback/skip → `qrcodes.Fprintln`). Preserve
  the `--qr` / `--qr-format` flag definitions and help text.
- **`cmd/tailscale/cli/qr.go` / `qr_test.go` deleted or renamed
  upstream:** restore the files from the last known-good commit
  (`b9cf75d3b` or later).
- **`docs/cli.md` conflicts:** keep the "QR Code Authentication" section
  and merge surrounding upstream CLI guideline edits normally.
- **Upstream changes `qrcodes` package or `BrowseToURL` handling:** adapt
  only the call sites in `up.go`; do not change the payload contract or
  detection rules without updating this document and `docs/cli.md`.

---

## 8. Known Limitations

1. **No expiry timestamp** — `expires_at` is not available at the CLI
   layer and is omitted from the payload.
2. **Server support required** — the JSON QR requires the control server
   to implement `GET /api/v1/registration/qr/<auth_id>`; servers without
   it cause the QR to be skipped (404/405) or fall back to URL QR.
3. **Mobile app support required** — mobile apps must be updated to
   parse the JSON QR payload; URL QR remains the compatible fallback.
4. **Heuristic server detection** — detection is substring-based
   (`login.tailscale.com`); look-alike domains containing that substring
   are treated as Tailscale.

---

## 9. Related Documentation

- `docs/cli.md` — user-facing QR code authentication documentation
- `ROADMAP.md` — FEAT-001 requirements and task history
- `FEAT-001-COMPLETION-REPORT.md` — original completion report
- `session.md` — session notes, including release and merge history

---

## 10. Additional Protected Feature: ANSI-Colored Half-Block QR Rendering

### Feature: ANSI-Colored Half-Block QR Rendering

**Feature ID:** QR-RENDER-001

**Implementation Session:** 2026-12-28

**Status:** Implemented

**Preservation Policy:** Protected Local Feature

**Purpose:**

Improve terminal QR code rendering for `tailscale up --qr` and
`tailscale login --qr` so that:

- Compact QR codes use half-block Unicode characters with ANSI colors and scan
  reliably on both dark and light terminal themes.
- A doubled full-block fallback is available for terminals or fonts without
  half-block glyphs.
- ASCII (`#`/spaces) remains the fallback for legacy or locked-down terminals.
- Automatic format detection no longer mis-detects common UTF-8 locales,
  unset/minimal-container locales, or falls back to `#` unnecessarily.

**Implemented Functionality:**

- `FormatSmall` (`--qr-format=small`, selected by `auto` in UTF-8 terminals):
  - renders `go-qrcode`'s `ToSmallString(true)` half-block output, two QR rows
    per terminal line;
  - glyph mapping: both dark = `█`, top dark = `▀`, bottom dark = `▄`, both
    light = space (` `);
  - wraps every non-empty line with ANSI SGR `\x1b[30;47m` (black foreground,
    white background) and resets with `\x1b[0m` after the line.
- `FormatLarge` (`--qr-format=large`): `ToString(true)` output where dark modules
  are doubled full blocks (`██`) and light modules are spaces; no ANSI escapes.
- `FormatASCII` (`--qr-format=ascii`): `ToString(true)` with `█` replaced by `#`;
  dark modules are `##`, light modules are spaces; ASCII-only, no ANSI escapes.
- Polarity corrected to `inverse = true` for all text formats so dark modules
  render as blocks and the quiet zone is blank/light (canonical black-on-white
  polarity).
- Linux `auto` locale detection (`isUTF8Locale`) honors
  `LC_ALL` → `LC_CTYPE` → `LANG` precedence, accepts `.UTF-8` and `.utf8`
  case-insensitively, captures `LC_ALL`, and treats an entirely unset locale
  (common in minimal container images such as Alpine without `locale(1)`) as
  UTF-8 so `auto` selects `small` instead of falling back to `ascii`.
- Existing behavior preserved: `auto` on a Linux console without half-block
  glyphs selects `large`; explicit non-UTF-8 (`C`/`POSIX` or other) locales
  select `ascii`; unknown formats return an error; `EncodePNG` and
  `ts_omit_qrcodes` builds are unchanged.

**Source Files:**

| File | Role |
|---|---|
| `util/qrcodes/qrcodes.go` | Modified: `Fprintln` polarity, `ansiBlackOnWhite`/`ansiReset` constants, `colorizeHalfBlocks`, `FormatSmall` ANSI wrapping |
| `util/qrcodes/format.go` | Modified: `FormatSmall` documentation |
| `util/qrcodes/qrcodes_linux.go` | Modified: `isUTF8Locale`, `locale()` captures `LC_ALL`, UTF-8 locale detection, unset-locale assumes UTF-8 |
| `util/qrcodes/qrcodes_test.go` | New: format rendering, polarity, unknown format, PNG tests |
| `util/qrcodes/qrcodes_linux_test.go` | New: UTF-8 locale detection and unset-locale tests |
| `docs/cli.md` | Modified: "QR Format Options" section documents `auto`/`ascii`/`large`/`small` |
| `CHANGELOG.md` | Modified: Unreleased feature and technical detail entries |

Related docs/notes: `session.md` (gitignored working notes).

**Dependencies and Integrations:**

- `github.com/skip2/go-qrcode` (`v0.0.0-20200617195104-da1b6568686e`):
  `ToSmallString(inverseColor)` and `ToString(inverseColor)` provide the glyph
  layout. `inverseColor=true` is required for dark-module-as-block polarity.
- `cmd/tailscale/cli/up.go`:
  `qrcodes.Fprintln(Stderr, qrcodes.Format(upArgs.qrFormat), qrContent)` is the
  CLI entry point; flags `--qr` and `--qr-format` (default `auto`).
- `tailscale.com/feature/buildfeatures` (`HasQRCodes`) and
  `tailscale.com/feature/featuretags` (`ts_omit_qrcodes`): the `util/qrcodes`
  implementation is built only with `!ts_omit_qrcodes`; disabled stubs live in
  `util/qrcodes/qrcodes_disabled.go`.
- Linux console detection dependencies (existing): `github.com/mattn/go-isatty`,
  `golang.org/x/sys/unix`.
- Documentation integration: `docs/cli.md` and `CHANGELOG.md`.

**Behavioral Contracts:**

- Public API signatures and format names are unchanged: `type Format string`;
  `FormatAuto = "auto"`, `FormatASCII = "ascii"`, `FormatLarge = "large"`,
  `FormatSmall = "small"`;
  `Fprintln(w io.Writer, format Format, s string) (n int, err error)`;
  `EncodePNG(s string, size int) ([]byte, error)`.
- `FormatSmall` output must:
  - use only `█`, `▀`, `▄`, and space for glyphs;
  - encode two vertical QR rows per output line;
  - map dark modules to `█`/`▀`/`▄` and light modules to spaces;
  - start every non-empty line with `\x1b[30;47m` and end it with `\x1b[0m`
    before the newline.
- `FormatLarge` output must contain only `█`, space, and newline, with dark
  modules as `██` and no ANSI escapes.
- `FormatASCII` output must contain only `#`, space, and newline, with dark
  modules as `##` and no ANSI escapes.
- All text formats must render the quiet zone as blank/light and dark modules as
  blocks/hashes (`inverse = true`); inverted polarity must not be reintroduced.
- `FormatAuto` selection must keep: UTF-8 locale → `small`; unset locale (no
  `LC_ALL`/`LC_CTYPE`/`LANG` configured, e.g. minimal containers) → `small`;
  Linux console where half-block glyphs are unavailable but full-block is
  available → `large`; explicit non-UTF-8 (`C`/`POSIX`) or no-block
  environment → `ascii`.
- `--qr-format` remains optional and defaults to `auto`; `--qr` continues to
  print the QR to `Stderr`.
- `FormatSmall` emits ANSI escapes unconditionally (including to non-TTY
  writers); `FormatAuto` returns `FormatSmall` for non-TTY writers on Linux
  after the locale check and always on non-Linux.
- Unknown `Format` values must return an error without writing QR output.

**Preservation Requirements:**

- Preserve the symbols and behavior in `util/qrcodes/qrcodes.go`,
  `util/qrcodes/format.go`, and `util/qrcodes/qrcodes_linux.go`: ANSI constants,
  `colorizeHalfBlocks`, `isUTF8Locale`, locale map handling (including treating
  an entirely unset locale as UTF-8), `inverse = true`, and all three format
  renderers.
- Preserve both test files and their expectations; do not delete tests that pin
  format polarity, glyph sets, ANSI wrapping, or locale precedence.
- Preserve the CLI integration (`cmd/tailscale/cli/up.go`) and flag surface
  (`--qr`, `--qr-format`) so `qrcodes.Fprintln` remains reachable.
- Preserve `docs/cli.md` QR format documentation and `CHANGELOG.md` entries.
- Keep `ts_omit_qrcodes` builds working; do not add unconditional uses of
  `qrcodes` symbols to packages compiled with that tag.
- Do not reintroduce `#` as the default output when Unicode is available, and do
  not remove ANSI colors from `FormatSmall` without explicit authorization.

**Mandatory Upstream Protection Rules:**

1. Remote upstream must not silently remove this feature.
2. Remote upstream must not replace its implementation with an incompatible version.
3. Remote upstream must not overwrite its locally customized business logic.
4. Remote upstream must not remove required components, dependencies, routes, APIs, configurations, or integrations.
5. Remote upstream refactoring must preserve the feature's existing behavior and interfaces.
6. If upstream deletes or replaces a file required by this feature, detect the impact and preserve the feature.
7. If upstream introduces a similar feature, do not automatically discard the current implementation.
8. Compatible upstream improvements should be integrated without sacrificing existing functionality.
9. When a conflict cannot be resolved safely, retain the current feature, isolate the conflict, and require review.
10. Removing or materially changing this protected feature requires explicit authorization.

**Feature Preservation During Future Merges:**

**Before merging upstream:**
- Read this preservation entry.
- Identify upstream changes affecting `util/qrcodes/qrcodes.go`,
  `util/qrcodes/format.go`, `util/qrcodes/qrcodes_linux.go`,
  `util/qrcodes/qrcodes_test.go`, `util/qrcodes/qrcodes_linux_test.go`,
  `cmd/tailscale/cli/up.go`, `docs/cli.md`, and `CHANGELOG.md`.
- Check for upstream changes to `github.com/skip2/go-qrcode` usage,
  `ToString`/`ToSmallString` semantics, or `ts_omit_qrcodes` build tags.
- Detect file deletion, replacement, renaming, or changes to `--qr-format`
  behavior.
- Identify potential compatibility conflicts (for example, upstream may add a
  different QR renderer or change polarity).

**During merging:**
- Preserve the feature's existing functionality and glyph/ANSI contracts.
- Integrate compatible upstream improvements (for example, new locale handling
  or QR library fixes) without sacrificing the ANSI half-block renderer.
- Use three-way merging for shared files (`docs/cli.md`, `CHANGELOG.md`,
  `cmd/tailscale/cli/up.go`, and `util/qrcodes/*`).
- Do not automatically choose upstream when a conflict affects protected local
  behavior; retain `FormatSmall` ANSI wrapping, `inverse = true`, and
  `isUTF8Locale` behavior.
- Require review for unresolved destructive conflicts.

**After merging:**
- Verify that every registered source file and integration remains valid.
- Run the verification commands below.
- Verify the user-facing behavior for `small`, `large`, `ascii`, and `auto`.
- Update this entry if legitimate changes were made.
- Record the merge outcome in the change history below.

**Verification:**

```bash
cd /home/denny/Project/tailscale-project/tailscale

# 1. Protected symbols still present
git grep -n 'ansiBlackOnWhite\|ansiReset\|colorizeHalfBlocks\|isUTF8Locale' -- util/qrcodes/

# 2. Format constants and renderers present
git grep -n 'FormatAuto\|FormatASCII\|FormatLarge\|FormatSmall' -- util/qrcodes/

# 3. CLI integration and docs present
git grep -n 'qr-format\|qrcodes.Fprintln' -- cmd/tailscale/cli/up.go
git grep -n 'Half-block characters' -- docs/cli.md

# 4. Tests
./tool/go vet ./util/qrcodes/
./tool/go test ./util/qrcodes/ -v
./tool/go test -tags ts_omit_qrcodes ./util/qrcodes/

# 5. CLI regression and build
./tool/go test ./cmd/tailscale/cli/ -run 'TestParseAuthURL|TestBuildRegistrationQR|TestIsHeadscaleOrCustomServer|TestUpFlagSetIsFrozen' -v
./tool/go build ./cmd/tailscale
```

Relevant tests added in this session:

- `TestFprintlnFormatSmall` — verifies ANSI line wrapping, exact half-block output
  equivalence (`ToSmallString(true)`), blank quiet zone, and allowed glyphs.
- `TestFprintlnFormatLarge` — verifies doubled full-block `█` output, no ANSI,
  polarity, and allowed glyphs.
- `TestFprintlnFormatASCII` — verifies `#`-only ASCII output, doubled `##`, no
  ANSI, polarity, and allowed glyphs.
- `TestFprintlnUnknownFormat` — verifies error for unknown format and no output.
- `TestEncodePNG` — verifies PNG output still has the PNG signature.
- `TestIsUTF8Locale` — verifies `.UTF-8`/`.utf8`/`C.UTF-8` acceptance,
  `LC_ALL` → `LC_CTYPE` → `LANG` precedence, and that an empty/unset locale
  assumes UTF-8.
- `TestLocaleUnsetAssumesUTF8` — verifies `locale()` + `isUTF8Locale()` treat
  cleared `LANG`/`LC_ALL`/`LC_CTYPE` as UTF-8 (container/minimal-environment
  regression test).

**Change History:**

- 2026-12-28 — Initial implementation: ANSI-colored half-block `small` format,
  doubled full-block `large` format, ASCII `#` fallback, canonical polarity
  (`inverse = true`), improved UTF-8 locale detection, added tests, updated
  `docs/cli.md` and `CHANGELOG.md`.
- 2026-12-29 — Fixed `auto` still falling back to `ascii` (`#`) in minimal
  environments where all locale variables are unset and `locale(1)` is absent
  (e.g. Alpine container images): `isUTF8Locale` now assumes UTF-8 when no
  locale is configured, and `locale()` skips running `locale(1)` in that case.
  Added `TestLocaleUnsetAssumesUTF8` and updated locale tests/docs/changelog.
  Verified inside `tailscale-local:dev` container that `auto` now emits ANSI
  half-blocks (19 ANSI lines, 0 `#`), while explicit `LANG=C` still emits `#`.


