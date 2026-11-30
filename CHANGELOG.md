# Changelog

## [v0.4.0](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.3.4...v0.4.0) - 2026-11-30

- Rename CLAUDE.md to AGENTS.md by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/62
- Update sacloud-sdk-go to v0.8.0 and other dependencies by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/74

## [v0.3.4](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.3.3...v0.3.4) - 2026-09-03

- Update sacloud-sdk-go to v0.1.0 by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/58
- Bump GitHub Actions by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/60
- Bump github.com/alecthomas/kong from 1.15.0 to 1.16.1 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/54
- Use Go 1.26/1.27 in workflows by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/61

## [v0.3.3](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.3.2...v0.3.3) - 2026-07-17

- Send Version as null instead of 0 when unveiling the latest secret by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/46
- Bump github.com/sacloud/sakumock from 0.4.0 to 0.6.0 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/45
- Bump actions/setup-go from 6.4.0 to 6.5.0 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/44

## [v0.3.2](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.3.1...v0.3.2) - 2026-06-20

- Replace SDK dependency with sacloud/sacloud-sdk-go by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/39
- Bump Songmu/tagpr from 1.18.3 to 1.20.0 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/38
- Bump goreleaser/goreleaser-action from 7.2.1 to 7.2.2 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/35

## [v0.3.1](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.3.0...v0.3.1) - 2026-05-01
- Replace in-repo localserver with sakumock by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/27
- Pin GitHub Actions to commit SHAs by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/29
- Build releases with Go 1.26 by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/31
- Test against Go 1.25 and 1.26, run checkout before setup-go by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/30
- Bump Go module dependencies by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/32

## [v0.3.0](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.2.0...v0.3.0) - 2026-03-12
- Add SecretNativeFunction for Jsonnet integration by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/22
- Bump github.com/alecthomas/kong from 1.13.0 to 1.14.0 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/21
- Bump golang.org/x/sys from 0.40.0 to 0.41.0 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/20
- Bump goreleaser/goreleaser-action from 6 to 7 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/18
- Bump github.com/sacloud/saclient-go from 0.2.6 to 0.3.1 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/19

## [v0.2.0](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.1.2...v0.2.0) - 2026-02-08
- Update secretmanager-api-go v0.2.1 to v0.3.1 by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/15
- Bump golang.org/x/sys from 0.39.0 to 0.40.0 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/13
- Add local SecretManager server for development by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/17

## [v0.1.2](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.1.1...v0.1.2) - 2026-01-03
- set SAKURA_* envs to SAKURACLOUD_* by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/11

## [v0.1.1](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.1.0...v0.1.1) - 2026-01-02
- Sanitize invalid characters in export env key by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/9

## [v0.1.0](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.0.3...v0.1.0) - 2026-01-01
- Add ExportEnvs function for library usage by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/7

## [v0.0.3](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.0.2...v0.0.3) - 2026-01-01
- Change export --name format to support inline options by @fujiwara in https://github.com/fujiwara/sakura-secrets-cli/pull/5
- Bump golang.org/x/sys from 0.38.0 to 0.39.0 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/4
- Bump actions/checkout from 5 to 6 by @dependabot[bot] in https://github.com/fujiwara/sakura-secrets-cli/pull/1

## [v0.0.2](https://github.com/fujiwara/sakura-secrets-cli/compare/v0.0.1...v0.0.2) - 2025-12-05

## [v0.0.1](https://github.com/fujiwara/sakura-secrets-cli/commits/v0.0.1) - 2025-12-05
