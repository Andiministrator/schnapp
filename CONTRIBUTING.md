# Contributing to Schnapp

*English · [Deutsch](CONTRIBUTING.de.md)*

Thanks for your interest. Schnapp is at an early stage; please open an issue before larger changes so we can agree on
the direction first.

## How this project is made

Most code and documentation is written by an AI model (Anthropic Claude) under the direction and review of the
maintainer. Contributions written by people are just as welcome. If you use AI tools yourself, say so in the pull
request.

## Ground rules

- **Wayland only.** No X11 code paths (`docs/adr/0007-*`).
- **Redaction is final.** Redacted or pixelated content must not be recoverable from any saved or exported file;
  blurring overwrites the pixels for good too, but is documented as guessable (ADR-0058).
  Changes in this area need a test that proves it.
- **No traces.** Generated files must not contain local paths, user, host or program names.
- **No real screenshots** in tests or documentation — they show private data. Generate test images instead.
- **Test files are named after what they test** (`rand_streifen_test.go`), not after a ticket or work step; ticket and
  finding numbers go into the comment above the test.
- **New dependencies** only with a clear benefit; name the purpose, the licence (GPL-3.0 compatible) and the
  alternative in the commit message (`docs/adr/0011-*`).
- **No cgo** beyond what Gio (with our patch) needs — that exception is `docs/adr/0003-*` addendum 2; anything else
  needs its own architecture decision (`docs/adr/0011-*`).

## Languages

- User interface texts: English is the source language. Write them as literals through `i18n.T("…")`,
  `i18n.TK("context", "…")` or `i18n.N("one …", "many …", n)`; every new text also needs a German entry in
  `internal/po/de.po` — `go test ./...` fails otherwise (`docs/adr/0014-*`). Use only these package functions in program code (no
  dot import of `i18n`, no calls through a `*Katalog`), so the check can find every text. After adding or removing a text, regenerate the template with
  `go test ./internal/i18n -run TestVorlage -update` (the test fails while `internal/po/schnapp.pot` is out of date).
- New translations: copy `internal/po/schnapp.pot` to `internal/po/<lang>.po`, fill in `Language` and `Plural-Forms`
  and translate every entry; the tests then check it like `de.po`. Dates and numbers follow the language too: the
  context `date format` holds a Go time layout, the context `status bar` the zoom figure (for example `100 %`).
  Users pick a language with `[general] language = <lang>` in `settings.ini` (default `auto`: from the environment).
- User documents (README, the user guide `docs/guide.md`, CONTRIBUTING) exist in English and German — update both in the same pull request.
- Working documents (`docs/`, `knowledge/`), commit messages and code comments are in German. English is fine in your
  pull request; the maintainer will adapt it.

## Design

Logo, colours, type and UI rules: [`brand/corporate-design.md`](brand/corporate-design.md) (German, PDF alongside);
logo files in [`brand/logo/`](brand/logo/README.md).

## Commits and checks

- Conventional Commits: `<type>(<scope>): <description>`, types `feat fix docs refactor chore style test perf ci`.
- Before a pull request: `gofmt`, `go vet ./...` and `go test ./...` in every module you touched.
- The root module links Gio, which needs cgo (`libwayland-dev`, `libegl-dev`, `libxkbcommon-dev`) and the build tags
  `novulkan,nox11` (no Vulkan headers, Wayland only). Pass them through the environment, e.g.
  `export GOFLAGS=-tags=novulkan,nox11`; do not use `go env -w`, which changes your global Go setup. Build the program
  with `go build -trimpath -o schnapp ./cmd/schnapp` (`-trimpath` keeps local paths out of the binary). With Nix,
  `nix develop` in the repository brings Go, these libraries, the tags and the tools the tests need.
- `third_party/gio/` is Gio with our patch (`docs/adr/0015-*`). If you change it, run `third_party/gio-patch.sh erzeugen` and
  commit the updated `third_party/gio-ausgabe.patch` together with it; CI checks that both match.
- Every source file we write starts with `SPDX-License-Identifier: GPL-3.0-or-later` (as a comment). Patches to
  third-party code (e.g. Gio) keep the upstream licence.

By contributing you agree that your contribution is licensed under GPL-3.0-or-later.
