## [0.4.0] - 2026-12-14

### Security

- Bump github.com/turbot/tailpipe-plugin-sdk from 0.9.2 to 0.9.5. (#55)
- Updates three Go libraries (compress, grpc and oras-go) to versions that fix known security issues. (#64)

### Improvements

- The plugin now ships as a static, pure-Go binary that runs on older Linux such as Rocky Linux 8. (#71)

### Bug fixes

- The plugin is now built on Tailpipe plugin SDK v0.10.1 and Go 1.26. (#62)

## v0.3.1 [2025-07-28]

_Dependencies_

- Recompiled plugin with [tailpipe-plugin-sdk v0.9.2](https://github.com/turbot/tailpipe-plugin-sdk/blob/develop/CHANGELOG.md#v092-2025-07-24) that fixes incorrect data ranges for zero‑granularity collections and prevents crashes in certain collection states. ([#27](https://github.com/turbot/tailpipe-plugin-apache/pull/27))

## v0.3.0 [2025-07-02]

_Dependencies_

- Recompiled plugin with [tailpipe-plugin-sdk v0.9.1](https://github.com/turbot/tailpipe-plugin-sdk/blob/develop/CHANGELOG.md#v091-2025-07-02) to support the `--to` flag, directional time-based collection, improved tracking of collected data and fixed collection state issues. ([#25](https://github.com/turbot/tailpipe-plugin-nginx/pull/25))

## v0.2.1 [2025-06-04]

- Recompiled plugin with [tailpipe-plugin-sdk v0.7.1](https://github.com/turbot/tailpipe-plugin-sdk/blob/develop/CHANGELOG.md#v071-2025-06-04) that fixes an issue affecting collections using a file source. ([#20](https://github.com/turbot/tailpipe-plugin-apache/pull/20))

## v0.2.0 [2025-06-03]

_Dependencies_

- Recompiled plugin with [tailpipe-plugin-sdk v0.7.0](https://github.com/turbot/tailpipe-plugin-sdk/blob/develop/CHANGELOG.md#v070-2025-06-03) that improves how collection end times are tracked, helping make future collections more accurate and reliable. ([#16](https://github.com/turbot/tailpipe-plugin-apache/pull/16))

## v0.1.1 [2025-04-03]

_Enhancements_

- Fixed `apache_access_log` table docs with correct default log format information.

## v0.1.0 [2025-04-02]

_What's new?_

- New tables added
  - [apache_access_log](https://hub.tailpipe.io/plugins/turbot/apache/tables/apache_access_log)
