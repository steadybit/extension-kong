# Changelog

## Unreleased

- fix: release binaries are no longer built with coverage instrumentation; it was meant for e2e test builds only
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v2.0.49

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19

## v2.0.48

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- golang.org/x/crypto v0.59.0 → v0.60.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v2.0.47

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: prefill query labels name what the query is filled with (e.g. "Prefill query with: Route ID" instead of "route-id"); the service prefill queries were labelled "route-id" and "route-name" before
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- Go 1.26.0 → 1.27.4
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.10.1 → v0.11.2
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/emicklei/go-restful/v3 v3.13.0 → v3.14.0
- github.com/fxamacker/cbor/v2 v2.9.1 → v2.10.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/go-openapi/jsonpointer v1.0.1 → v1.0.3
- github.com/go-openapi/jsonreference v1.0.1 → v1.0.3
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/imdario/mergo v0.3.16 (removed)
- github.com/kong/go-kong v0.80.1 → v0.80.2
- github.com/spf13/pflag v1.0.10 → v1.1.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- github.com/tidwall/gjson v1.19.0 → v1.20.6
- github.com/tidwall/pretty v1.2.1 → v1.3.1
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v2 v2.4.4 → v2.4.5
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/crypto v0.58.0 → v0.59.0
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0
- k8s.io/utils v0.0.0-20260626114624-be93311217bd → v0.0.0-20261023123148-ca04ba58ecab
- sigs.k8s.io/json v0.0.0-20250730193827-2d320260d730 → v0.0.0-20260909141634-11ed52e25bc5

## v2.0.46

- build(deps): bump alpine from 3.24 to 3.25
- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: expect a discovery error for an untrusted certificate in e2e
- chore: give the e2e test a reachable Kong instance
- chore: stop passing the unused token to ghcr-cleanup (#297)
- fix: discovery reports an error when no Kong instance can be reached
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v2.0.45

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/kong/go-kong from 0.80.0 to 0.80.1
- build(deps): bump the steadybit group across 1 directory with 3 updates
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#287)
- ci: restart test environments without the deployer token (#292)
- ci: stop passing unused secrets to the shared workflow (#290)

## v2.0.44

- build(deps): bump github.com/testcontainers/testcontainers-go

## v2.0.43

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_api/v2
- chore(deps): bump golang.org/x/net to v0.62.0
- feat: show the HTTP status code of the Kong request termination attacks
- feat: show the Kong response details and traffic filters in groups
- feat: the request termination attacks show the HTTP status code directly, and the response details and traffic filters (consumer, trigger) in the groups "Response Details" and "Traffic Filter" on platforms that support parameter groups

## v2.0.42

- build(deps): bump github.com/KimMachineGun/automemlimit

## v2.0.41

- build(deps): bump github.com/kong/go-kong from 0.79.0 to 0.80.0
- build(docker): build with golang:1.27-alpine to pick up Go patch releases
- chore(deps): bump action_kit_test to v1.4.13 (#280)
- feat: support Kong admin APIs with self-signed certificates (#278)

## v2.0.40

- build(deps): bump github.com/kong/go-kong from 0.78.0 to 0.79.0
- build(deps): bump goreleaser/goreleaser from v2.18.2 to v2.18.3

## v2.0.39

- chore(deps): bump golang.org/x/net to v0.61.0
- chore(deps): update go toolchain to 1.27.2

## v2.0.38

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v2.0.37

- build(deps): bump goreleaser/goreleaser from v2.18.1 to v2.18.2

## v2.0.36

- Add OpenTelemetry tracing support
- Update dependencies

## v2.0.35

- build(deps): bump goreleaser/goreleaser from v2.18.0 to v2.18.1
- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v2.0.34

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump goreleaser/goreleaser from v2.17.1 to v2.18.0

## v2.0.33

- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- build(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1

## v2.0.32

- build(deps): bump github.com/moby/go-archive from 0.2.0 to 0.3.0

## v2.0.31

- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- build(deps): bump github.com/testcontainers/testcontainers-go
- chore(deps): bump steadybit kits and drop Go patch pin (#263)
- chore(deps): pin goreleaser build toolchain to go1.26.6
- chore(deps): use go-version-file, drop patch pin (go 1.26) (#262)

## v2.0.30

- build(deps): bump github.com/kong/go-kong from 0.77.0 to 0.78.0

## v2.0.29

- build(deps): bump goreleaser/goreleaser from v2.17.0 to v2.17.1
- feat: support filtering targets out of discovery

## v2.0.28

- chore(deps): update dependencies

## v2.0.27

- build(deps): bump github.com/kong/go-kong from 0.76.1 to 0.77.0
- ci: skip build on .trivyignore.yml-only changes [skip ci]

## v2.0.26

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump github.com/testcontainers/testcontainers-go
- build(deps): bump golang.org/x/crypto from 0.51.0 to 0.52.0
- build(deps): bump goreleaser/goreleaser from v2.16.0 to v2.17.0
- chore(deps): bump go to 1.26.5 (#254)
- chore: add Claude Code workflows (#248)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- fix: don't panic when matching Kong routes whose optional name (or id) is unset — `FindRoute` now nil-guards the comparisons (and the not-found error no longer dereferences an unset service name)
- fix: guard nil route name/id when matching Kong routes (#249)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#256)

## v2.0.25

- build(deps): bump alpine from 3.23 to 3.24
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#242)

## v2.0.24

- build(deps): bump github.com/kong/go-kong from 0.75.1 to 0.76.0
- build(deps): bump github.com/kong/go-kong from 0.76.0 to 0.76.1
- build(deps): bump goreleaser/goreleaser from v2.15.4 to v2.16.0
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v2.0.23

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v2.0.22

- Bump Go to 1.26.3
- Update dependencies

## v2.0.21

- Bump Go to 1.26.2
- Update dependencies

## v2.0.20

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v2.0.19

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v2.0.18

- Update dependencies

## v2.0.17

- Update dependencies

## v2.0.16

- Update dependencies

## v2.0.15

- Updated dependencies

## v2.0.14

- Updated dependencies

## v2.0.13

- update dependencies
- Use uid instead of name for user statement in Dockerfile

## v2.0.12

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v2.0.11

- Update dependencies (go 1.22)

## v2.0.10

- Update dependencies

## v2.0.9

- Update dependencies

## v2.0.8

- Update dependencies

## v2.0.7

- Update dependencies

## v2.0.6

- Added `pprof` endpoints for debugging purposes
- Update dependencies

## v2.0.5

- Possibility to exclude attributes from discovery

## v2.0.4

- update dependencies

## v2.0.3

- migration to new unified steadybit actionIds and targetTypes

## v2.0.2

- update dependencies

## v2.0.1

- update dependencies

## v2.0.1

 - add linux package build

## v2.0.0

 - Refactoring using `action_kit_sdk`
 - Read only file system

## v1.7.0

 - Print build information on extension startup.

## v1.6.1

 - Fix an issue that can occur with routes without an ID or name. Contributed by [@achoimet](https://github.com/achoimet).

## v1.6.0

 - Support creation of a TLS server through the environment variables `STEADYBIT_EXTENSION_TLS_SERVER_CERT` and `STEADYBIT_EXTENSION_TLS_SERVER_KEY`. Both environment variables must refer to files containing the certificate and key in PEM format.
 - Support mutual TLS through the environment variable `STEADYBIT_EXTENSION_TLS_CLIENT_CAS`. The environment must refer to a comma-separated list of files containing allowed clients' CA certificates in PEM format.

## v1.5.0

- Support for the `STEADYBIT_LOG_FORMAT` env variable. When set to `json`, extensions will log JSON lines to stderr.

## v1.4.1

 - Use more specific Kong API gateway API endpoints to avoid security issues related to forbidden API endpoints. Contributed by [@achoimet](https://github.com/achoimet).

## v1.4.0

 - New discovery for Kong routes. Contributed by [@achoimet](https://github.com/achoimet).
 - New request termination attack for Kong routes. Contributed by [@achoimet](https://github.com/achoimet).

## v1.3.0

 - The log level can now be configured through the `STEADYBIT_LOG_LEVEL` environment variable. Contributed by [@achoimet](https://github.com/achoimet).

## v1.2.0

 - Update `go-kong` and use the new APIs so that plugin creation, updates and deletions happen using Kong API paths that are specific to services, i.e., located under `/services`.

## v1.1.1

 - Raise version of the request termination attack to `v1.1.1` to update the configuration within Steadybit.

## v1.1.0

 - Ability to define response bodies, `Content-Type` and triggers. Contributed by [@achoimet](https://github.com/achoimet).

## v1.0.0

 - Initial release
