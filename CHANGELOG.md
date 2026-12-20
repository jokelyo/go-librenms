# Changelog

## [0.4.1](https://github.com/jokelyo/go-librenms/compare/v0.4.0...v0.4.1) (2026-12-20)


### Bug Fixes

* decode device location returned as an object (LibreNMS 26.9) ([#28](https://github.com/jokelyo/go-librenms/issues/28)) ([4149b7e](https://github.com/jokelyo/go-librenms/commit/4149b7e837b4fec6fa961c76994747af24eef342))

## [0.4.0](https://github.com/jokelyo/go-librenms/compare/v0.3.0...v0.4.0) (2026-12-20)


### ⚠ BREAKING CHANGES

* support LibreNMS 26.x API ([#24](https://github.com/jokelyo/go-librenms/issues/24))

### Features

* support LibreNMS 26.x API ([#24](https://github.com/jokelyo/go-librenms/issues/24)) ([99c333d](https://github.com/jokelyo/go-librenms/commit/99c333dea546296bbc88574808a28c6c9aeb2a46))

## 0.3.0
 * Add basic slog logging

## 0.2.0
 * Implement alert methods

## 0.1.3
 * Set device latitude/longitude fields as Float64

## 0.1.2
* Add Float64 type to handle Location attributes; they are sometimes returned as floats and sometimes as strings

## 0.1.1
 * Fix http err handling; add tests

## 0.1.0

Initial release. Supports CRUD(-ish) ops for these resources (primarily for [terraform-provider-librenms](https://github.com/jokelyo/terraform-provider-librenms)):
 * Alert Rules
 * Devices
 * Device Groups
 * Locations
 * Services
