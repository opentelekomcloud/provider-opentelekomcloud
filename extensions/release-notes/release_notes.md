# v1.2.0

## What's Changed
* upbound release notes for `v1.1.0` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/193
* [feat] LTS implementation by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/194
* [feat] add missing `RDS` #56 `VPC` #55 resources by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/198
* [doc] best practices by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/200
* docs: webidentity auth flow by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/204
* chore(tf): bump provider to `1.37.14` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/207
* feat(WAF)!: onboard service and replace kinds by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/205
* fix(initProvider): populate `managementPolicies` into terraform `WorkspaceStore` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/210
* chore(deps): bump go.opentelemetry.io/otel/trace from 1.44.0 to 1.47.0 in the go_modules group across 1 directory by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/201
* fix(clusterv3.cce): disable late-init for conflicting `masters`/`multi_az` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/214
* Add `DMS` references and `TopicV2` #7 by @bakhterets in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/203
* fix(lb): use SSA map list for `public_ip` to unblock `LoadbalancerV3`refresh by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/217
* docs: revamp readme.md and add service coverage by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/212

## New Contributors
* @bakhterets made their first contribution in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/203

**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v1.1.0...v1.2.0

# v1.1.0

## What's Changed
* [feat] add WebIdentity authentication (beta) by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/186
* chore(tf provider): regen provider with `v1.37.11` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/192


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v1.0.2...v1.1.0

# v1.0.2

## What's Changed
* [EOL]: remove SFS capacity oriented config #169 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/171
* [chore] regen provider with `v1.37.10`; add test for `OBS` `EP` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/175
* [fix(elb)]: eip assignment, subnetSelector and LateInitialize #176 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/177
* feat: add `opentelekomcloud_cce_node_pool_config_v3` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/179
* upbound release notes for v1.0.2 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/180


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v1.0.1...v1.0.2

# v1.0.1

## What's Changed
* docs: #162 add description for examples by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/163
* chore(deps): bump google.golang.org/grpc from 1.79.3 to 1.83.2 in the go_modules group across 1 directory by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/160
* chore(tf): regen provider with `v1.37.8` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/164
* release notes for v1.0.1 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/168


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v1.0.0...v1.0.1

# v1.0.0

## What's Changed
* tests: nightly automated testing by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/141
* Add AI Assisted Badge to README by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/145
* introduce new vars for multiregion-tests by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/147
* chore: upgrade golangci-lint@v2.12.2 and add constants for repeated tf resource names by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/149
* feat: OBS implementation + e2e testing by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/142
* fix nameSelector and e2e for `instancev2.compute` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/153
* fix(linter): golangci-lint `goconst` errors in OBS conf by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/154
* upgrade go v1.26.5 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/151
* chore(deps): bump golang.org/x/net from 0.48.0 to 0.55.0 in the go_modules group across 1 directory by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/128
* feat: `sfs` implementation and e2e testing. by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/156
* Breaking(fix): Consistent field names for selectors and refs by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/157
* release notes for `v1.0.0` - stable by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/159


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.10.1...v1.0.0

# v0.10.1

## What's Changed
* feat: add `vpc_ip_address_group_v3` - chore: regen provider with `1.37.1` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/137
* release notes for v0.10.1 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/139


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.10.0...v0.10.1

# v0.10.0

## What's Changed
* actions: publish upbound extension automaticly by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/113
* add support for `secondarycidrv3` -  regen provider with 1.36.66 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/120
* feat: added `opentelekomcloud_evs_snapshot_v2`, by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/124
* tests:  random names in `spec.forProvider` to avoid conflicting resource by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/126
* docs: only activate modern APIs in default quick start installs by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/127
* tests: run tests one by one instead of merging them together by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/131
* [feat]: IAM implementation + e2e testing by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/129
* release notes for `v0.10.0` by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/134


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.9.0...v0.10.0

# v0.9.0

## What's Changed
* docs: import manual by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/100
* docs: provider upgrade manual by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/99
* docs: move to doc dir by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/101
* feat: add support for basic kms by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/103
* bug: remove softlink for upbound doc by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/104
* Release notes for upbound marketplace by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/107
* chore(deps): bump go.opentelemetry.io/otel from 1.39.0 to 1.41.0 in the go_modules group across 1 directory by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/105
* chore: Regen provider with v1.36.63 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/108
* release notes for v0.9.0 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/109


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.8.0...v0.9.0

# v0.8.0

## What's Changed
* tests: #74 CI test examples  by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/87
* docs: #84 upbound marketplace readme by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/86
* chore: Regen provider with v1.36.61 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/94
* chore(deps): bump google.golang.org/grpc from 1.72.1 to 1.79.3 in the go_modules group across 1 directory by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/91
* Documentation update with T Cloud Public branding by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/96
* chore(deps): bump github.com/antchfx/xpath from 1.2.0 to 1.3.6 in the go_modules group across 1 directory by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/97


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.7.1...v0.8.0

# v0.7.1

## What's Changed
* chore: workflow to check if we are on latest provider by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/47
* docs: Contrib guide by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/48
* bug: #50 allow manual exec, checkout makefile for provider version by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/51
* feat: #61 implement uptest by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/62
* remove up as prerequesit for installation and modify installation ins… by @tischrei in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/66
* Revise README for namespace and provider config updates by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/67
* feat/testing: #64 e2e testing triggered by PR comments by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/68
* Add kubectl command to check managed resources by @tischrei in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/71
* Update testing docs #63 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/73
* fix apiVersion in examples by @tischrei in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/72
* add issue tracker to readme.md by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/77
* int: #74 basic cce example for testing by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/76
* actions: add option to skip import testing by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/79
* docs: #38 deploymentruntimeconfig example by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/80
* int: #74 updated namespaced rds example by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/78
* tests: #74 various examples by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/83
* docs: symlink upbound docs by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/85

## New Contributors
* @tischrei made their first contribution in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/66

**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.7.0...v0.7.1

# v0.7.0

## What's Changed
* feat: GeminiDB instance and readme update by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/29
* feat: bump terraform provider to 1.36.54 by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/30
* feat: labels and examples for swr resources by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/33
* Upgrading the provider to Upjet v2 by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/36
* Skip eco/check if noop is detected by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/41
* Update README for Crossplane v2 support by @dombisza in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/40


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.6.2...v0.7.0

# v0.6.2

## What's Changed
* feat. Bump provider version to 1.36.52 by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/28


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.6.1...v0.6.2

# v0.6.1

## What's Changed
* fix: switch FipAddressExtractor and EipAddressExtractor to resource.Observable by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/27


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.6.0...v0.6.1

# v0.6.0

## What's Changed
* feat: switch to crossplane v2 / add more resources by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/24
* chore: ci update by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/26


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.5.0...v0.6.0

# v0.5.0

## What's Changed
* Sync repository with upjet-provider-template@90fdc76 and update upjet to v1.9.0 by @cerealsnow in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/23

## New Contributors
* @cerealsnow made their first contribution in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/23

**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.4.0...v0.5.0

# v0.4.0

## What's Changed
* feat: loadbalancer v3 configurations removed v2 version by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/19


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.3.0...v0.4.0

# v0.3.0

## What's Changed
* feat: update networking, vpc, nat add logtank modules by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/14
* Update README.md by @Persimmonboy in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/13
* feat: labels and selectors for dcs InstanceV2 by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/15
* feat: add dds instance and backup selectors by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/16
* feat: labels for dis resources by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/17
* feat: labels for dns resources by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/18


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.2.0...v0.3.0

# v0.2.0

## What's Changed
* added selectors for vpc and ecs by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/9
* Rds selectors by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/10
* upjet lib update to v1.4.1 by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/11
* Selectors and configurations for CCE resources by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/12


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/compare/v0.1.0...v0.2.0

# v0.1.0

## What's Changed
* Bump tj-actions/changed-files from 34 to 41 in /.github/workflows by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/1
* Bump golang.org/x/net from 0.15.0 to 0.23.0 by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/2
* Bump google.golang.org/protobuf from 1.31.0 to 1.33.0 by @dependabot[bot] in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/3
* regeneration of v1beta1 api by @anton-sidelnikov in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/4
* Change CI related files by @Persimmonboy in https://github.com/opentelekomcloud/provider-opentelekomcloud/pull/8


**Full Changelog**: https://github.com/opentelekomcloud/provider-opentelekomcloud/commits/v0.1.0

