# Changelog

All notable changes are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.2.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded minimum dependencies to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0` before bumping to `goblade-spaceless v0.2.0`. Public Go APIs are unchanged. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

## [0.1.0] - 2026-12-14

### Added

- `spaceless.Spaceless` applies the PHP whitespace replacement to an HTML string.
- `blade.Option` registers `@spaceless` and `@endspaceless` in GoBlade.
- `laravel.Package` and `laravel.BladeOption` install the directive in Laravel for Go.
- Tests replay 124 PHP fixtures and document each deliberate difference.
