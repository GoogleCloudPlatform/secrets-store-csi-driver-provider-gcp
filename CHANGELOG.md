# secrets-store-csi-driver-provider-gcp Changelog

All notable changes to secrets-store-csi-driver-provider-gcp will be documented in this file. This file is maintained by humans and is therefore subject to error.

## unreleased

None

## v1.23.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.23.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.23.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.23.0`

Digest: `sha256:8a96803c9f827c19ab313ca36f7defadd9f0440d2d9f402beab612aa9a621ac6`

### Changes & Security Fixes

* build(deps): bump golang to 1.27.5 and golang.org/x/net (#703)
* fix: validate regional locations in resource regexes (#702)
* feat: add ALLOW_PROVIDER_ADC env var and harden auth handling (#701)

## v1.22.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.22.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.22.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.22.0`

Digest: `sha256:5e40fa1cd758a7fc0c3f2fdb320f68a6f71c1fa91a7acf7b31b148c891f341cf`

### Changes & Security Fixes

* fix: synchronize concurrent access to regional client maps (#698)

## v1.21.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.21.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.21.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.21.0`

Digest: `sha256:838234d4c1d6c5f899ec52c90ef74e345d1f8515a5deae77c7af03000072f8af`

### Changes & Security Fixes

* build(deps): bump golang from 1.27.2 to 1.27.4 and replace deprecated `Transport.Dial` with `DialContext` (#695)

## v1.20.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.20.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.20.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.20.0`

Digest: `sha256:bfc510a5b660c62aeefeba24ac213e8096cb8acb6f24fa4fbe9ccdc9f11240d0`

### Changes & Security Fixes

* Add dynamic universe domain and TPC support (#687)
* chore(deps): bump go.opentelemetry.io/otel to v1.47.0 to fix CVE-2026-128085 (#692)

## v1.19.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.19.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.19.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.19.0`

Digest: `sha256:d75de980398bf14f07088ac36dea472b7b4d4cdc11b6335723020cc6ab0c8c28`

### Changes & Security Fixes

* build(deps): bump golang from 1.26.6 to 1.27.2 (#675)

## v1.18.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.18.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.18.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.18.0`

Digest: `sha256:243989324e95935e55b469803ad03791b2f25fcb0dc673cf34844cdf8f10d622`

### Changes & Security Fixes

* Update dependabot config for tools and docker (#662)
* bump google.golang.org/grpc to resolve vulnerabilities (#661)
* bump google.golang.org/grpc from 1.83.1 to 1.83.2 in /tools (#660)
* ci: authenticate to GCP via Workload Identity Federation in e2e workflow (#657)
* bump google.golang.org/grpc from 1.82.1 to 1.83.1 in /tools (#656)

## v1.17.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.17.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.17.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.17.0`

Digest: `sha256:459a0c5542d1ef355babafa004cde3937f7a4bbdaeea3f9be71a8f044f8c2544`

### Changes & Security Fixes

* Updated go version to 1.26.5 from 1.26.3 (#651)

## v1.16.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.16.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.16.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.16.0`

Digest: `sha256:68d388881ec9445a873763fe6a39f9a8276970ed7478fbc8776565d16667af1e`

### Changes & Security Fixes

* Updated go version to 1.26.5 from 1.26.3 [647] (https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/647)
* build(deps): bump google.golang.org/grpc from 1.79.3 to 1.82.1 in /tools [646] (https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/646)


## v1.15.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.15.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.15.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.15.0`

Digest: `sha256:c87cfa3e8be097c0034f136fb56e37d76966430b69223c12d179398ea0584576`

### Changes & Security Fixes

* Update go version to v1.26.3 from v1.26.2 and opentelemetry version [634] (https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/634)
* Add pragyass as human admin for gcp project and remove arpan [631](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/631)
* Updating go version to v1.26.2 from v1.25.8 [630] (https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/630)


## v1.12.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.12.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.12.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.12.0`

Digest: `sha256:0a6a474769a0c450c94f2d131fae78e3179d81dd059df8f922a40f7b229530c0`

### Changes & Security Fixes

* Update golang version to 1.25.5 [619](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/619)
* Refactor Github Action per b/485167538 [622] (https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/622)
* build(deps): bump go.opentelemetry.io/otel/sdk from 1.39.0 to 1.40.0 [623] (https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/623)
* Upgrade go to 1.25.8 and dependencies [626] (https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/626)

## v1.11.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.11.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.11.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.11.0`

Digest: `sha256:c506476df12f50d6749167562cfb18af935ce8dd7a5b1006a313519dd021ecfd`

### Changes & Security Fixes

* Add support for connection through proxy [603](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/603)

## v1.10.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.10.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.10.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.10.0`

Digest: `sha256:05bea4c2732eeba048278e6ea89e16cbb45f260f88b2ccb79f91ba189acfde51`

### Changes & Security Fixes

* Fix e2e Tests [568](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/568)
* Add support to add custom go proxy [583](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/583)
* Reduce logs noise if fleetWorkloadIdentity is used  [602](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/602)
* Update Go Dependencies for gRPC bugfix [608](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/608)
* Update go dependencies [610](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/610)

## v1.9.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.9.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.9.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.9.0`

Digest: `sha256:183c92fbe7905ebe09ccec6496e91b7b615b1e88096576bc100d46fe97fe9770`

### Changes & Security Fixes

* Support for ParameterManager versions [548](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/548)
* Update go dependencies [565](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/565)
* Support for the YAML [555](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/555)
* Added better log visibility [561](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/561)

## v1.8.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.8.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.8.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.8.0`

Digest: `sha256:430b629bc757e5e6aa667793645b64af232519003a976dd4046c050b1ac8acbb`

### Changes & Security Fixes

* Allow using delegated IAM with Pod Workload Identity [425](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/425)
* Upgrade base image to static-debian12 [523](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/523)
* Dependencies upgrade [538](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/538)

## v1.7.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.7.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.7.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.7.0`

Digest: `sha256:16206089381c7f9b70442b4ed97e65bc34daec1ee26a5c5de7453a24f0f1de13`

### Changes & Security Fixes

* Enable Workload Identity Federation with Kubernetes and add docs [459](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/459)
* Add flag to allow nodepublishsecretref [486](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/486)
* Dependencies upgrade [495](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/495)

## v1.6.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.6.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.6.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.6.0`

Digest: `sha256:cb0cb5e7abf9487619f2a55acf4c608c8c17599d1b889cc88cb73356740f846b`

### Changes & Security Fixes

* Support for regional secrets [447](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/447)
* Dependencies upgrade - golang version to 1.23 [458](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/458)
* Protobuf encoding for core K8s APIs [455](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/455) 


## v1.5.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.5.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.5.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.5.0`

Digest: `sha256:a493a78bbb4ebce5f5de15acdccc6f4d19486eae9aa4fa529bb60ac112dd6650`


### Changes & Security Fixes

* Dependencies upgrade
* Change the owner of the mount volume to the user other than root. [#370](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/370)
* Removing and syncing duplicate configs [#349](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/349)


## v1.4.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.4.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.4.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.4.0`

Digest: `sha256:bf97decbbd5b5894662c438b6720bc3e42815301a507f5a52bd75771c0488cb6`


### Changes & Security Fixes

* Update Go version to 1.21 and dependencies [#344](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/344) [#342](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/342) [#306](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/306)
* Adding Seccomp security and preventing mount propagation [#284](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcppull/284)
* Use secure container config [#321](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/321)
* Set mount propagation mode to None [#318](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/318)
* Expose priorityClassName variable to the helm chart [#303](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull303)



## v1.3.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.3.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.3.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.3.0`

Digest: `sha256:af3dde5fca31b17599d71cd5ec63b52289a1efcee26d0fa4205e9da39a5f53f4`


### Changes & Security Fixes

* Have DaemonSet tolerate arm64 nodes [#250](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/250)
* Develop a Sustainable Solution for using Workload Identity [#274](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/274)
* Prevent the sharing of any host namespaces [#289](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/289)
* Modify Helm DaemonSet to prevent the sharing of host namespaces [#290](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/290)
* Make filesystem read only [#292](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/292)
* Dependency Updates [#294](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/294)


## v1.2.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.2.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.2.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.2.0`

Digest: `sha256:b7dde5ed536b2c6500c9237e14f6851cf8a2ff6d7a72656c3741be38e2cddf4d`

See CHANGELOG.md for more details.

### Added

* Per-secret file permissions [#182](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/182).
* `arm64` multi-platform image [#193](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/193).
* Fleet Workload Identity (Anthos Bare Metal) Support [#190](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/190) (read more at [docs/fleet-wif-notes.md](docs/fleet-wif-notes.md)).

### Changed

* Many dependencies updated and now built with go 1.20.

## v1.1.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.1.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.1.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.1.0`

Digest: `sha256:f7fd197984e95f777557ba9f6daef6c578f49bcddd1080fba0fe8f2c19fffd84`

### Changed

* Remove default logging of request/responses. This is intended to make logs
  less verbose and more actionable.
  [#161](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/161)

## v1.0.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.0.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.0.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v1.0.0`

Digest: `sha256:cb491d4af4776ac352aac415676918fa7cd4ef1671e71c579175ef3e2820af09`

### Changed

* No code changes. This release is corresponds with the `v1.0.0` release of the
[secrets-store-csi-driver](https://github.com/kubernetes-sigs/secrets-store-csi-driver/releases/tag/v1.0.0).
* The deploy yaml no longer includes the `/var/lib/kubelet/pods` HostPath. This
was needed when the plugin wrote the files to the pod filesystems but is not
used since `v.0.5.0` set `-write_secrets=false`.

## v0.6.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.6.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.6.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.6.0`

Digest: `sha256:2733764e6c008fd5d846f7e8a0795502acdc5c0997aac2effb66f39776386786`

### Added

* `-sm_connection_pool_size` and `-iam_connection_pool_size` flags added with default value of `5`. Added as part of an optimization to reuse the same Secret Manager client across all `Mount` operations. [#94](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/issues/94)
* Secrets can now be written to nested paths. The `path` parameter is also added as an alias for `fileName` in the `SecretProviderClass`. [#125](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/issues/125)

### Removed

* The `-write_secrets` flag has been removed. All writes to the pod filesystem will now be done by the CSI driver
  instead of this plugin. This requires `v0.0.21+` of the `secrets-store-csi-driver`. [#98](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/issues/98)

### Changed

* Updated dependencies to bring in an updated Secret Manager client with better retry behavior for `RESOURCE_EXHAUSTED` errors. [#135](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/135)
* Updated build to use go1.17 [#137](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/137)

## v0.5.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.5.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.5.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.5.0`

Digest: `sha256:f2e84e7ae583ae048be54c8083fe6c2708116d540c5955b9ad732ac512d50dd4`

### Changed

* The `-write_secrets` flag defaults to `false`. This requires `v0.0.21+` of the `secrets-store-csi-driver`. [#98](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/issues/98)
* `wrote secret` and `added secret to response` log messages moved to level 5 (viewable by setting `-v=5`). [https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/120](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/120)

### Added

* Specify `auth: provider-adc` in the SecretProviderClass to use application default credentials instead of the mount's pod's workload identity. [#101](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/issues/101)

## v0.4.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.4.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.4.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.4.0`

Digest: `sha256:d4b3b361dbf41ae407532358ec89510a20fc15d6e9620fd27f281c1e8f6db864`

### Added

* `-write_secrets` flag. Set `-write_secrets=false` with `v0.0.21+` of the `secrets-store-csi-driver` to have the driver write the secrets instead of this provider. This will be made the default in `v0.5.0`. [#98](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/issues/98)

## v0.3.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.3.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.3.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.3.0`

Digest: `sha256:90eeaef1afcbac988fb9f5a96222dff91f79920e9fa1c0d4200688ebc2680622`

### Changed

* `AccessSecretVersion` is attempted on all secrets in a `SecretProviderClass` before returning any errors or writing any data to the filesystem [#83](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/83). This allows all errors to be reported together. `SecretProviderClass`s that attempt to load ~hundreds of secrets may encounter memory pressure issues.

### Added

* `klog` structured logging [#80](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/80)
* `grpc` mount request and response metadata logging [#85](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/85)
* Initial prometheus metrics collection [#85](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/85)
* `livenessProbe` [#85](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/85)
* [Debugging documentation](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/blob/v0.3.0/docs/debugging.md) [#85](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/85)
* Optional pprof debugging endpoint [#88](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/88)

## v0.2.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.2.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.2.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.2.0`

Digest: `sha256:214f7aec249aaf450106eddd4455221f84283e8df2751ef5c70b6b1a69e598a0`

### Fixed

* Cleanup unix domain socket [#69](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/69)

### Changed

* Validate filenames against regex `[-._a-zA-Z0-9]+` and max length of 253 [#74](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/74)

## v0.1.0

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.1.0`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.1.0`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin:v0.1.0`

Digest: `sha256:625419e2104639f16b45a068c05a1da3d9bb9e714a3f3486b0fb11628580b7c8`

### Breaking

If you were using a previous version, note that the following resources have
been removed and should be deleted from your cluster:

* `ClusterRoleBinding`: `secretproviderclasses-workload-id-rolebinding`
* `ClusterRole`: `secretproviderclasses-workload-id-role`

These RBAC rules gave the CSI driver the necesssary permissions to perform
workload ID auth. The introduction of the grpc interface will have the plugin
`DaemonSet` perform these operations instead.

Driver now requires v0.0.14+ of the CSI driver with:
`--grpc-supported-providers=gcp;` set.

### Added

* Set Usage Agent String [#31](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/31)
* `DEBUG` environment variable [#40](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/40)
* Support for `nodePublishSecretRef` authentication [#58](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/58)
* Switched to a grpc interface between the driver and plugin
  [#47](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/issues/47).
  This enables support for experimental driver features including periodic
  re-fetching of secrets.

### Changed

* Plugin no longer needs to GET pod information [#29](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/pull/29)
* The default installed namespace changed from `default` to `kube-system`

## Initial Release

Images:

* `asia-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin@sha256:e8b491a72eb3f3337005565470972f41c52a8de47fc5266d6bf3e2a94d88df26`
* `europe-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin@sha256:e8b491a72eb3f3337005565470972f41c52a8de47fc5266d6bf3e2a94d88df26`
* `us-docker.pkg.dev/secretmanager-csi/secrets-store-csi-driver-provider-gcp/plugin@sha256:e8b491a72eb3f3337005565470972f41c52a8de47fc5266d6bf3e2a94d88df26`

Digest: `sha256:625419e2104639f16b45a068c05a1da3d9bb9e714a3f3486b0fb11628580b7c8`

* Initial image built from [`8929e57`](https://github.com/GoogleCloudPlatform/secrets-store-csi-driver-provider-gcp/tree/8929e57f988dc87840d13c35235f5889d11c8005)
