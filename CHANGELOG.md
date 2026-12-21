# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [9.7.0] - 2026-12-17

### Added

- Workers: Add an `EKSConfig` in Ignition format for Flatcar worker node pools of EKS clusters, enabled with `providerIntegration.workers.eksConfig.enabled`. It carries the same worker configuration as the `KubeadmConfig`: files, pre and post commands, the kubelet configuration, node labels and taints, and a Butane twin of the Container Linux Config units, directories and filesystems. The node pool field `maxPods` sets the kubelet `maxPods`. Node pools with `os: al2023` get none. The provider references it in the MachinePool bootstrap with the `cluster.internal.workers.eksConfig.name` template.
- Apps: Add `cilium-extensions` HelmRelease, installed after `cilium`. It holds resources that need Cilium's CRDs, such as the CiliumNodeConfigs for ENI IP pre-allocation per node size. Disabled by default.
- Apps: Add `security-profiles-operator` v0.1.1.
- Control Plane: Add a `policies.kyverno.io/v1` PolicyException next to each `kyverno.io/v2` one for Kamaji control planes, so the exceptions also apply to the CEL (ValidatingPolicy) versions of the policies. The CEL ones are always rendered with Kamaji; set `global.kyvernoPolicyExceptions.legacy.enabled: false` to stop rendering the legacy ones, or `global.kyvernoPolicyExceptions.enabled: false` to render none.
- Control Plane: Label the Kamaji `kyverno.io/v2` PolicyExceptions with `policy.giantswarm.io/migrated-to-cel: "true"`, to mark them as migrated to CEL.

### Changed

- Control Plane: Move the Kamaji PolicyExceptions from the `policy-exceptions` namespace to `kube-system`.
- Control Plane: Enable API server aggregator routing by default, so webhooks and aggregated APIs are reached directly at endpoint IPs. This rolls the control plane nodes.
- Cilium: Discover the API server endpoints and fail over between them by default, so agents do not depend on the API load balancer. Only applies with cilium-app v1.7.0 or later, and providers can turn it off.

### Fixed

- Apps: Quote `clusterName` in the cluster-probes values, so a cluster name YAML reads as another type, such as one made only of digits, still reaches the chart as a string. The cluster-probes values schema requires a string.
- Control Plane: Remove the duplicate `app.kubernetes.io/managed-by` label from the Kamaji PolicyExceptions. The hardcoded `kyverno-policy-operator` value was overridden by `Helm` anyway.
- Control Plane: The Kamaji etcd PolicyException now matches the etcd Pods and Jobs. A stray `"` at the end of its name pattern meant it matched nothing.
- Apps: Quote the cluster name in the values of cert-manager-crossplane-resources, cluster-autoscaler, cluster-autoscaler-crossplane-resources, external-dns, external-dns-crossplane-resources, kamaji-etcd, observability-bundle and security-bundle. A cluster name YAML reads as another type, such as one made only of digits, now reaches these charts as a string, which their values schemas require.
- SELinux: Node bootstrap no longer fails when a file is removed while `restorecon` relabels the node. `restorecon` now ignores removed files.
- Apps: Pass `apiServerPort` to cluster-probes as an integer, not a quoted string. The cluster-probes values schema requires an integer, so its HelmRelease failed to install.

### Removed

- Teleport: Remove the unused `providerIntegration.teleport.version` value. No template read it.

## [9.6.0] - 2026-11-16

### Added

- Apps: Add `cluster.app.version.satisfies` helper to gate app values on a semver constraint of the deployed app version, including release candidates, dev builds and version overrides.

### Fixed

- Apps: cert-manager release candidates and dev builds of v4 and newer get the v4 values.

## [9.5.0] - 2026-11-04

### Added

- Control Plane: Add `internal.advancedConfiguration.controlPlane.apiServer.enableAggregatorRouting` to set `--enable-aggregator-routing` on KubeadmControlPlane (disabled by default).

### Changed

- Apps: Nest net-exporter `DNSCheck` and `Hosts` default values under `NetExporter` to match the chart's values schema.
- Control Plane: Harden kube-scheduler on KubeadmControlPlane and KamajiControlPlane following the [Kubernetes scheduler hardening guide](https://kubernetes.io/docs/concepts/security/hardening-guide/scheduler/). Set `--profiling=false`, `--tls-cipher-suites` (same list as kube-apiserver), `--authentication-skip-lookup=false`, `--authentication-tolerate-lookup-failure=false`, `--permit-address-sharing=false` and `--permit-port-sharing=false`. The scheduler now fails to start if it cannot look up its authentication configuration from the API server. `--bind-address=0.0.0.0` and `/metrics` in `--authorization-always-allow-paths` are kept for metrics scraping.

## [9.4.0] - 2026-10-23

### Added

- Apps: Add `providerIntegration.apps.<app>.extraConfigs` so provider charts can add templated config maps or secrets to an app's values.

## [9.3.0] - 2026-10-22

### Added

- Ignition: Expose `sysctl` and `sysfs` configuration per node pool via `kernel.sysctls` (`/etc/sysctl.d/90-node-pool.conf`) and `kernel.sysfs` (`/etc/tmpfiles.d/00-node-pool.conf`). The parameters required by kubelet's `protectKernelDefaults` cannot be set by name, and the Image Builder and Cilium sysctl configuration keeps precedence.

### Changed

- Ignition: Rename `/etc/sysctl.d/hardening.conf` to `80-hardening.conf` so it sorts after Flatcar's `65-baselayout.conf` but before Image Builder's `99-sysctl.conf` and Cilium's `99-zzz-override_cilium.conf`. Previously the unprefixed file sorted last and overrode both. As a result, nodes now run with `fs.inotify.max_user_watches = 524288` (previously `16384`) and `net.ipv4.conf.all.rp_filter = 0` (previously `1`).
- Ignition: Clean up sysctl hardening. Drop keys already set by Image Builder or Cilium (`fs.inotify.max_user_watches`, `fs.inotify.max_user_instances`, `net.ipv4.conf.all.rp_filter`, `vm.overcommit_memory`, `kernel.panic`, `kernel.panic_on_oops`). Stop disabling `net.ipv4.tcp_timestamps`, since modern kernels randomize timestamp offsets.

### Removed

- Ignition: Remove `os-hardening.service`. Its `sysctl -p` duplicated what `systemd-sysctl` already applies at boot. Its `gpasswd` calls had no effect: glibc merges group memberships from `/usr/share/baselayout/group` (via `nss-usrfiles`) regardless of `/etc/group`.

## [9.2.0] - 2026-10-19

### Added

- Apps: Add `global.connectivity.cni.managed` (default `true`). When `false`, Cilium isn't rendered and is dropped from the dependencies of every app.

### Removed

- Apps: Remove the static `aks` exceptions for the Cilium dependency of network policies and CoreDNS.

## [9.1.0] - 2026-10-13

### Added

- Workers: Add `nodeLabelsTemplateName` and `taintsTemplateName` hooks under `providerIntegration.workers.kubeadmConfig`. They name provider templates, rendered once per node pool, that add kubelet node labels and taints.

### Removed

- Workers: Remove the `karpenter.sh/unregistered:NoExecute` taint from Karpenter node pools. Provider charts must add it via `taintsTemplateName`.

## [9.0.2] - 2026-10-05

### Changed

- `kubeadm`: Exclude `/etc/.systemd-confext` from `restorecon`.

## [9.0.1] - 2026-10-05

### Changed

- Cilium: Replace the catch-all `- operator: Exists` toleration on `cilium-operator` with an explicit list.

## [9.0.0] - 2026-09-29

### Removed

- Chart: Remove App to HelmRelease migration.

## [8.4.2] - 2026-10-05

### Changed

- `kubeadm`: Exclude `/etc/.systemd-confext` from `restorecon`.

## [8.4.1] - 2026-10-05

### Changed

- Cilium: Replace the catch-all `- operator: Exists` toleration on `cilium-operator` with an explicit list.

## [8.4.0] - 2026-09-29

### Added

- Add `filesTemplateName` hook under `providerIntegration.workers.kubeadmConfig`. It names a provider template that renders a YAML list of files, once per node pool, so that a provider can deploy files to selected node pools only. A node pool for which the template renders nothing keeps its `KubeadmConfig` spec, and therefore its spec hash, unchanged.
- Enable `mergeDefaultEvictionSettings` to keep defaults for eviction like `nodefs.available` and `nodefs.inodesFree` which would otherwise be set to 0. This rolls all nodes.

### Fixed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.

## [8.3.2] - 2026-09-25

### Changed

- Stop deleting and recreating `/etc/ssl/certs` on nodes for fixing SELinux labeling, so any custom certificates placed there directly are preserved.

## [8.3.1] - 2026-09-23

### Added

- Add the `app.kubernetes.io/component` label with the app name to the resources rendered per app, so they can be listed together.

### Changed

- Cilium: Replace the catch-all `- operator: Exists` toleration on the `hubble-relay`, `hubble-ui` and `certgen` components with an explicit list.

## [8.3.0] - 2026-09-15

### Changed

- Enable the `ClusterTrustBundle` and `ClusterTrustBundleProjection` feature gates (Kubernetes 1.33+) and the `PodCertificateRequest` feature gate (Kubernetes 1.35+) by default on kube-apiserver, kube-controller-manager and kubelet.

## [8.2.0] - 2026-09-09

### Added

- Add `preKubeadmCommandsTemplateName` and `postKubeadmCommandsTemplateName` hooks under `providerIntegration.controlPlane.kubeadmConfig` and `providerIntegration.workers.kubeadmConfig`. They name a provider template that renders a YAML list of additional kubeadm commands, once for the control plane and once per node pool for workers.

## [8.1.0] - 2026-09-07

### Added

- Add `internal.advancedConfiguration.kubelet.evictionHard` values. Providers need them to tell autoscalers such as Karpenter how much of a node's resources is allocatable.
- SELinux: Add `global.components.selinux.writablePolicyStore` value (default `true`) to allow loading additional SELinux policies.

### Changed

- SELinux: Keep AVC audit logs (required for SELinux policy generation).
- SELinux: Relabel the whole filesystem except read-only `/usr` (previously only `/etc/kubernetes`).
- SELinux: Correctly label CA certificates in `/etc/ssl/certs` for mounting into containers.
- App to HR Migration: Skip v35.0.0 pre-releases and update `docker-kubectl` to v1.36.4.
- Chart: Rework HelmRelease clean-up job.

## [8.0.0] - 2026-08-21

### Changed

- Chart: Migrate Apps to HelmReleases.

## [7.0.0] - 2026-08-04

### Added

- Add `cert-manager-crossplane-resources` HelmRelease.

### Changed

- Migrate `coredns` HelmRelease values to the new `coredns-app` zone-aware interface.
- Rename the internal `coredns` control plane helper to align with the `controlPlane` values key.

## [6.8.0] - 2026-07-14

### Changed

- Updated `cert-manager` to v4.0.0 and migrated the values to match the new chart's schema.
- Support templating on the `global.apps.<name>.extraConfigs.name` field.

## [6.7.0] - 2026-06-17

### Changed

- Add support for AKS clusters
- Add support for disabling the external autoscaler annotation (`cluster.x-k8s.io/replicas-managed-by: "external-autoscaler"`) on `MachinePools`.
- Refactor `providerIntegration.resourcesApi.machinePoolResourcesEnabled` into an object `providerIntegration.resourcesApi.machinePoolResources` and move `externalAutoscaler` under it (now `providerIntegration.resourcesApi.machinePoolResources.externalAutoscaler`).

### Fixed

- Control Plane: Ensure components start correctly when SELinux is set to enforcing.

## [6.6.0] - 2026-06-01

### Added

- Feature Gates: Add support for defining maximum Kubernetes version.

### Changed

- Bump Flux OCIRepository version to v1.
- Control Plane: Remove handling of clusterRole resources for kamaji Datastore CRs and create kamaji-etcd polex here.

## [6.5.0] - 2026-05-20

### Changed

- Control Plane: Make etcd image tag configurable. ([#841](https://github.com/giantswarm/cluster/pull/841))
- Chart: Require `global.release.version` if using Releases to give a better rendering error message.
- Chart: Fix validation errors.

## [6.4.0] - 2026-04-15

### Added

- Apps: Add External DNS Crossplane Resources.

## [6.3.0] - 2026-04-02

### Changed

- Configure `observability-bundle` with the management cluster name.

## [6.2.0] - 2026-03-31

### Added

- Apps: Deploy `cluster-autoscaler` inCluster in Azure.
- MachineDeployment: Add CAPI autoscaler annotations (`cluster-api-autoscaler-node-group-min-size`/`max-size`) when `minSize`/`maxSize` are set on a node pool (only in Azure).

### Changed

- Apps: Skip `kyverno-crds` dependency for `cluster-autoscaler` when deployed inCluster.
- Apps: Add cluster-probes HelmRelease to deploy ServiceMonitors for probing workload cluster API server endpoint from the management cluster. Configurable via `global.apps.clusterProbes` with default module `http_2xx_insecure` for self-signed certificates.

## [6.1.0] - 2026-03-17

### Added

- Apps: Add Cluster Autoscaler Crossplane Resources.

### Changed

- Helpers: Use `.Chart.AppVersion` in `app.kubernetes.io/version` label.

## [6.0.0] - 2026-03-09

### Added

- Control Plane: Add Kamaji control plane support with `KamajiControlPlane` resource, Kamaji etcd HelmRelease, automation RBAC, and cleanup jobs. ([#740](https://github.com/giantswarm/cluster/pull/740))

### Changed

- Cluster API: Migrate to API `v1beta2`.

### Removed

- Cluster API: Remove `strategy.rollingUpdate.deletePolicy` from node pools.

## [5.3.1] - 2026-03-04

### Fixed

- Apps: Change `rbac-bootstrap` default role from `read-all` to `view` and add additional groups for token forwarded cases.

## [5.3.0] - 2026-02-26

### Changed

- Apps: Use OCIRepository source for `rbac-bootstrap` HelmRelease.

## [5.2.0] - 2026-02-26

### Added

- Apps: Add `rbac-bootstrap` as a default HelmRelease app with a default ClusterRoleBinding for `giantswarm:giantswarm-admins`.

## [5.1.2] - 2026-01-21

### Changed

- Control Plane: Move `node-cidr-mask-size` patch out of `enablePriorityAndFairness` conditional block. ([#741](https://github.com/giantswarm/cluster/pull/741))

## [5.1.1] - 2025-12-16

### Changed

- Refactored control plane resource configuration: replaced `providerIntegration.resourcesApi.controlPlaneResourceEnabled` boolean flag= with a unified `controlPlaneResource` object containing `enabled` (boolean) and `provider` (enum: `kubeadm`|`kamaji`) fields. This provides a cleaner, more extensible API for supporting multiple control plane providers.
- Apps: Make Teleport Kube Agent depend on Prometheus Operator CRD. ([#733](https://github.com/giantswarm/cluster/pull/733))
- Chart: Update sandbox image to v3.10.1. ([#734](https://github.com/giantswarm/cluster/pull/734))
- Chart: Render `cloud-config` flag for Kubernetes < v1.34.0 only. ([#736](https://github.com/giantswarm/cluster/pull/736))
- Chart: Always render `cloud-provider` flag. ([#738](https://github.com/giantswarm/cluster/pull/738))

## [5.1.0] - 2025-12-10

### Added

- Add `insecure` flag to containerd mirrors to configure them as http instead of hard coding https.
- Add `debug.level` flag to containerd mirrors to configure containerd logging verbosity.
- Add `overridePath` flag to containerd mirrors to configure containerd `override_path` flag.
- Add support for Kubernetes Structured Authentication Configuration for OIDC providers. This feature allows configuring multiple OIDC issuers and is supported on **Kubernetes 1.34+**. The feature is disabled by default and can be enabled via `global.controlPlane.oidc.structuredAuthentication.enabled`. When enabled, the API server uses `AuthenticationConfiguration` instead of legacy `--oidc-*` flags. **Note:** Existing OIDC configuration (legacy flags) is automatically migrated and configured as the first issuer in the new structure, ensuring a seamless transition. This feature also adds support for custom CEL expressions for claim mappings and claim validation rules.

### Changed

- Chart: Update sandbox image to v3.10. ([#731](https://github.com/giantswarm/cluster/pull/731))

## [5.0.0] - 2025-11-25

### Removed

- Remove helm `Job` that cleans up `HelmReleases`. This was needed because we were letting Helm delete the infra cluster and control plane Custom Resources, instead of letting CAPI controllers handle the deletion. This has been fixed, so the `Job` is no longer required.

## [4.6.0] - 2025-11-20

### Changed

- Refactor containerd configuration to use `config_path` (`/etc/containerd/certs.d`) and `hosts.toml` for registry mirrors, ensuring proper fallback order (local cache -> mirrors -> upstream).
- Move containerd registry authentication to `hosts.toml` headers, as `registry.configs` is ignored when `config_path` is enabled.

## [4.5.1] - 2025-11-12

### Changed

- Helpers: Fix `cluster.app.in-release`.

## [4.5.0] - 2025-11-12

### Added

- Add `priority-classes` app to deploy curated Giant Swarm priority classes.

### Changed

- Add required install values to a `required.yaml` file and update values schema.

## [4.4.1] - 2026-04-21

### Changed

- Control Plane: Make etcd image tag configurable. ([#841](https://github.com/giantswarm/cluster/pull/841))

## [4.4.0] - 2025-10-28

### Added

- Add `MachineHealthCheck` for machine pool worker nodes (requires "machine pool machines" feature in the CAPI infrastructure provider). This can be turned on per node pool (default off). Use `maxUnhealthy=20%` as default (for control plane nodes, the default remains at `40%`).
- Conditionally add node-problem-detector-app if specific conditions are enabled in a node pool's machine health check properties.

### Fixed

- Cleanup job now also deletes HelmChart CRs to prevent leftover resources when suspending HelmReleases during cluster deletion.

## [4.3.0] - 2025-10-23

### Added

- Enable `MutableCSINodeAllocatableCount` feature gate on all v1.33+ clusters by default.
- Add `minKubernetesVersion` field to feature gate definitions for better version control.

### Changed

- **Breaking**: The `MutableCSINodeAllocatableCount` feature gate is not recommended for use with Kubernetes v1.33+ clusters as it may cause compatibility issues.

## [4.2.0] - 2025-10-14

### Added

- Chart: Add CDI support for containerd.

## [4.1.0] - 2025-10-14

### Added

- `NodeRestriction` admission plugin is now enabled by default on all clusters.
- `OwnerReferencesPermissionEnforcement` admission plugin is now enabled by default on all clusters.
- Expose `rollingUpdate` values in the node pools to configure the `MachineDeployments`.
- Chart: Add feature gate support for scheduler and kubelet.

### Changed

- Update HelmRelease ApiVersion to from v2beta1 to v2.

## [4.0.3] - 2025-10-10

### Changed

- Chart: Render `cloud-config` flag for Kubernetes < v1.33.0 only.

## [4.0.2] - 2025-10-06

### Changed

- Chart: Render `cloud-provider` flag for Kubernetes < v1.33.0 only.

## [4.0.1] - 2025-09-24

### Fixed

- Removed `karpenter` app from schema, as it's defined in the schemas of the charts depending on the `cluster` chart.

## [4.0.0] - 2025-09-18

### Added

- Add `karpenter` app to schema so that users can pass custom configuration when installing it.

### Removed

- Removed `capi-node-labeler` app. From now on, the worker nodes won't have the `node-role.kubernetes.io/worker` or `node.kubernetes.io/worker` labels.

## [3.0.1] - 2025-09-12

### Changed

- Chart: Simplify containerd configuration by using a single config file for both control-plane and worker nodes.

## [3.0.0] - 2025-09-11

### Removed

- Chart: Obsolete default config with mirroring for Docker Hub registry.
- **BREAKING CHANGE:** Cgroups v1 is not supported anymore. The `.internal.advancedConfiguration.cgroupsv1` and `.global.nodePools.().cgroupsv1` flags have been removed.

## [2.6.2] - 2025-09-02

### Removed

- Chart: Remove deprecated `azure-container-registry-config`.

## [2.6.1] - 2025-08-24

### Changed

- Values: Fix schema. ([#580](https://github.com/giantswarm/cluster/pull/580))

## [2.6.0] - 2025-08-13

### Added

- Add `enabled` flag to `providerIntegration.workers.kubeadmConfig` to disable the rendering of the `KubeadmConfig` resource.
- containerd: Add flag to enable SELinux.

## [2.5.0] - 2025-07-31

### Changed

- Set defaults for net-exporter App.
- Configure cilium to use the k8s hostname defined in the cluster-info ConfigMap

## [2.4.0] - 2025-06-03

### Changed

- Introduce `type` property in the node pools to be consumed by provider charts when they want to use `karpenter`.

## [2.3.0] - 2025-05-15

### Added

- Support for region-specific container registry mirror configuration via `mirrorsTemplateName` property.
- Make `ntpd` configurable.
- Enables setting taints on worker nodes, controller nodes, or all of them, by adding the following values:
  - `providerIntegration.kubeadmConfig.taints`
  - `providerIntegration.controlPlane.kubeadmConfig.taints`
  - `providerIntegration.workers.kubeadmConfig.taints`
- Configure the `kubelet` to register Control Plane nodes with the `node-role.kubernetes.io/control-plane` taint.

## [2.2.1] - 2025-05-14

### Changed

- Make HelmRelease options configurable per app.
- Set Cilium HelmRelease timeout to 1hs and disable remediation.

## [2.2.0] - 2025-03-18

### Added

- Preventing container with Nvidia runtime taking down the whole node going OOM by properly isolating the container.

### Removed

- Apps: Remove source config from external-dns defaults.

## [2.1.1] - 2025-03-03

### Changed

- Helpers: Fix `cluster.app.in-release`. ([#452](https://github.com/giantswarm/cluster/pull/452))

## [2.1.0] - 2025-02-27

### Changed

- Don't render Apps or HelmReleases if they are not found in the Release

## [2.0.1] - 2025-02-18

### Changed

- Values: Fix `coredns-extensions` type. ([#437](https://github.com/giantswarm/cluster/pull/437))
- Values: Fix `giantswarm-cluster-suite` and `network-policies` type. ([#439](https://github.com/giantswarm/cluster/pull/439))

## [2.0.0] - 2025-02-17

### Added

- Add NVIDIA container runtime support in containerd config
- Apps: Add `etcd-defrag`. ([#418](https://github.com/giantswarm/cluster/pull/418))
- Apps: Add `coredns-extensions`. ([#423](https://github.com/giantswarm/cluster/pull/423))

### Changed

- :warning: Kubernetes >= v1.30 **Remove outdated TLS cipher suites `TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305`.**
- Changed `teleport` data directory to `/`
- Check that apps requested by `include "cluster.app.catalog"` are listed in the `Release` since else, empty catalog names are produced and the chart deploys fine but fails later at `App`/`HelmRelease` deployment
- Set `.install.remediation.retries` of `.spec.install` and `.spec.upgrade` of HelmReleases to -1
- Make `nodeCidrMaskSize` default to 25 instead of 24.

## [1.7.0] - 2024-12-06

### Added

- Add `teleport-init` systemd unit to handle initial token setup before `teleport` service starts

### Changed

- Improve `teleport` service reliability by adding proper file and service dependencies and pre-start checks

## [1.6.0] - 2024-10-10

### Changed

- Allow configuring `cgroups` v1 or v2 compatibility per node pool, instead of the whole cluster. Control plane nodes always use cgroups v2.
- Fix new line in additionalFields.

### Added

- Added support for `groupsPrefix` and `usernamePrefix` to OIDC configuration

## [1.5.2] - 2024-10-05

### Added

- Added support for `Upholds` within unit section of custom systemd configuration

## [1.5.1] - 2024-10-03

### Changed

- Pass `Template` object through to generated systemd unit values.

## [1.5.0] - 2024-10-03

### Added

- Added support for `Service` section in custom systemd configuration
- Added support for `After`, `Requires`, `Wants` and `BindsTo` within unit section of custom systemd configuration
- Added support for passing Helm templating from provider chart values through to systemd unit templates
- Added support for `Before` and `PartOf` within unit section of custom systemd configuration
- Added support for `Restart`, `Environment` and `EnvironmentFile` within service section of custom systemd configuration

### Changed

- Switch systemd Service ExecStart to an array to support multiple commands

## [1.4.1] - 2024-09-23

### Fixed

- Remove deprecation message for `customNodeLabels` and `customNodeTaints`, because they are not deprecated.

## [1.4.0] - 2024-09-23

### Added

- Allow configuring `kube-controller-manager` `--node-cidr-mask-size` flag.
- Chart: Support multiple service account issuers.\
  Change `providerIntegration.controlPlane.kubeadmConfig.clusterConfiguration.apiServer.serviceAccountIssuer` to plural `providerIntegration.controlPlane.kubeadmConfig.clusterConfiguration.apiServer.serviceAccountIssuers` and render them in the specified order as `--service-account-issuer` parameters for the API server.

### Changed

- Only add the `customNodeLabels` value to the kubelet `node-labels` argument in the `KubeadmConfig` when `customNodeLabels` is defined.

## [1.3.0] - 2024-09-06

### Added

- Allow to enable `auditd` service through `global.components.auditd.enabled`.

## [1.2.2] - 2024-09-05

### Fixed

- Set `MachineDeployment` Kubernetes version from release

## [1.2.1] - 2024-08-16

### Fixed

- Ensure SSH config is deployed to nodes when `giantswarm` user creation is enabled.

## [1.2.0] - 2024-08-14

### Added

- Add toggle to enable creation of `giantswarm` user on nodes.

### Changed

- Deprecate usage of `.Values.global.connectivity.network.allowAllEgress`.

## [1.1.0] - 2024-08-07

### Added

- Apps: Add `observability-policies` v0.0.1. ([#283](https://github.com/giantswarm/cluster/pull/283))
- `cluster.os.name` named template that returns the operating system name.
- `cluster.os.releaseChannel` named template that returns the operating system release channel.
- `cluster.os.version` named template that returns the operating system version.
- `cluster.os.tooling.version` named template which is used to obtain the OS tooling (capi-image-builder) version.

### Changed

- Use already existing helper function to render all common labels in the `MachineHealthCheck` CR.
- Remove unnecessary new lines before and after the labels field in the CRs.
- Apps: Depend on `kyverno-crds` instead of `kyverno`. ([#285](https://github.com/giantswarm/cluster/pull/285))
- Set `kubeProxyReplacement` to `'true'` instead of deprecated value `strict` in cilium values.
- Apps: Bump `cluster-autoscaler` to v1.29.3-gs1. ([#286](https://github.com/giantswarm/cluster/pull/286))
- Deprecate `cluster.component.flatcar.version` named template in favor of `cluster.os.version`.

## [1.0.0] - 2024-07-24

### Changed

- Support `pauseProperties` with `null` values.
- Add MC Zot deployment as a registry mirror for `gsoci.azurecr.io` registry. This is the new default behavior.

### Added

- Tests for checking rendered containerd config.

## [0.36.0] - 2024-07-19

This release removes the `CronJobTimeZone` feature gate as it becomes stable and is included in Kubernetes v1.29.

For Kubernetes <v1.29, you will need to re-enable it using the respective values.

### Removed

- Feature Gates: Remove `CronJobTimeZone`. ([#267](https://github.com/giantswarm/cluster/pull/267))

## [0.35.0] - 2024-07-08

### Added

- Kubelet insecure mode

## [0.34.1] - 2024-07-05

### Fixed

- Restore single dependency for `k8s-audit-metrics` app.

## [0.34.0] - 2024-07-04

### Changed

- Enable `StatefulSetAutoDeletePVC` feature gate on all clusters.
- Update observability-bundle version from 1.3.4 to 1.4.0.
- Update cert-manager-app version from 3.7.7 to 3.7.8.

## [0.33.1] - 2024-07-02

### Added

- Add new `giantswarm-cluster-suite` app that provides basic Kubernetes resources others apps need in workload cluster.
- New flag that allows switching from Chart Operator backed App Platform to Flux backed App Platform.

### Changed

- Made `external-cloud-volume-plugin` setting optional in the controller-manger configuration.

## [0.33.0] - 2024-06-20

### Fixed

- Use app catalog from the Release CR if new releases are used.
- Use app dependencies from the Release CR if new releases are used.
- Add missing k8s-audit-metrics dependency (kyverno).

## [0.32.0] - 2024-06-18

### Added

- Add `.global.components.containerd.localRegistryCache` Helm values and support for in-cluster, local registry cache mirrors in `containerd` configuration.
  In such cases, the registry should be exposed via node ports and `containerd` connects via that port at `127.0.0.1` via HTTP (only allowed for this single use case).

## [0.31.4] - 2024-06-12

### Fixed

- Allow empty values in labels

## [0.31.3] - 2024-06-12

### Fixed

- Change Helm values validation so that `Values.global.release.version` object is not yet required.

## [0.31.2] - 2024-06-12

### Fixed

- Change Helm values validation so that `Values.global.release` object is not yet required.

## [0.31.1] - 2024-06-12

### Fixed

- Allow forward slashes in labels and annotations

## [0.31.0] - 2024-06-12

### Added

- This PR adds support for using Release CRs and getting Kubernetes, Flatcar and apps version, catalog and dependencies
  from there. This change is fully backward compatible, and it requires that new flag `$.Values.providerIntegration.useReleases`
  is set to `true`. The default value of `$.Values.providerIntegration.useReleases` is `false`, so cluster chart version
  can be safely updated.

## [0.30.1] - 2024-06-07

### Fixed

- Fix `prometheus-blackbox-exporter` and `k8s-audit-metrics` apps to use the correct chart name.

## [0.30.0] - 2024-06-06

### Added

- Add `prometheus-blackbox-exporter` and `k8s-audit-metrics` apps.

## [0.29.0] - 2024-05-31

### Fixed

- Set nodepool name on MachineHealth for MachineDeployments.

## [0.28.0] - 2024-05-30

### Fixed

- Fix wrong indentation for owner field of KubeadmConfig files.
- Fix `unable to select an IP from default routes` error by adding `network-online.target` as dependency for kubeadm service.

## [0.27.0] - 2024-05-28

### Added

- Add MachineDeployment resource template.
- Add MachineHealthCheck resource template to NodePools.
- API Server: Make feature gates configurable. ([#201](https://github.com/giantswarm/cluster/pull/201))\
  - Values: Make `providerIntegration.controlPlane.kubeadmConfig.clusterConfiguration.apiServer.featureGates` reusable.
  - Values: Add `internal.advancedConfiguration.controlPlane.apiServer.featureGates`.
  - API Server: Implement `internal.advancedConfiguration.controlPlane.apiServer.featureGates`.
- Controller Manager: Make feature gates configurable. ([#203](https://github.com/giantswarm/cluster/pull/203))\
  - Values: Add `internal.advancedConfiguration.controlPlane.controllerManager.featureGates`.
  - Values: Add `providerIntegration.controlPlane.kubeadmConfig.clusterConfiguration.controllerManager.featureGates`.
  - Controller Manager: Implement `cluster.internal.controlPlane.kubeadm.clusterConfiguration.controllerManager.featureGates`.

### Changed

- **BREAKING** Replace `COREOS_EC2_HOSTNAME` with `Values.providerIntegration.environmentVariables.hostName` to support multiple providers.
- **BREAKING** Replace `COREOS_EC2_IPV4_LOCAL` with `Values.providerIntegration.environmentVariables.ipv4` to support multiple providers.

- Update cluster-autoscaler-app to 1.27.3-gs9.
- HelmReleases are deployed from a single generic template and details about apps that are deployed as HelmReleases are in `helm/cluster/files/helmreleases` (similarly to `helm/cluster/files/apps`).
- HelmReleases can be configured with `.Values.ephemeralConfiguration.<app name>` in the same way like App resources. Available values are:
  - `versionOverride` to override app version,
  - `catalogOverride` to override catalog (e.g. when you use development build version of your app), and
  - `disable` to disable rendering and deployment of the app.
- `chartName` is now optional when specifying app details in `helm/cluster/files/apps/<app name>.yaml` or `helm/cluster/files/helmreleases/<app name>.yaml`, and if it is not specified, `appName` property value will be used.
- `catalog` is now optional when specifying app details in `helm/cluster/files/apps/<app name>.yaml` or `helm/cluster/files/helmreleases/<app name>.yaml`, and if it is not specified, `"default"` value will be used.
- containerd: Append content hash to configuration secret name. ([#158](https://github.com/giantswarm/cluster/pull/158))\
  This ensures nodes roll whenever containerd configuration is changed.\
  **NOTE:** This also causes nodes to roll when upgrading to this version.

### ⚠️ Breaking changes for cluster-$provider apps

> _Note: This is NOT a breaking change for customers. Team Turtles handles updates of cluster chart in cluster-$provider apps and updates Helm values accordingly._

- Remove deprecated `.Values.providerIntegration.resourcesApi.ciliumHelmReleaseResourceEnabled` Helm value.
- Remove deprecated `.Values.providerIntegration.resourcesApi.coreDnsHelmReleaseResourceEnabled` Helm value.
- Remove deprecated `.Values.providerIntegration.resourcesApi.networkPoliciesHelmReleaseResourceEnabled` Helm value.
- Remove deprecated `.Values.providerIntegration.resourcesApi.verticalPodAutoscalerCrdHelmReleaseResourceEnabled` Helm value.

## [0.26.0] - 2024-05-16

### Added

- Restart containerd before kubeadm command.

## [0.25.0] - 2024-05-14

### ⚠️ Breaking changes

- Revert https://github.com/giantswarm/cluster/pull/152 because it introduced invalid containerd config which caused containerd to silently partially fail and not apply registry mirrors config.

## [0.24.0] - 2024-05-10

### Added

- Add capi-node-labeler app (disabled by default).
- Add cert-exporter app (disabled by default).
- Add cert-manager app (disabled by default).
- Add chart-operator-extensions app (disabled by default).
- Add cilium-servicemonitors app (disabled by default).
- Add cluster-autoscaler app (disabled by default).
- Add etcd-kubernetes-resources-count-exporter app (disabled by default).
- Add external-dns app (disabled by default).
- Add k8s-dns-node-cache app (disabled by default).
- Add metrics-server app (disabled by default).
- Add net-exporter app (disabled by default).
- Add node-exporter app (disabled by default).
- Add observability-bundle app (disabled by default).
- Add security-bundle app (disabled by default).
- Add teleport-kube-agent app (disabled by default).
- Add vertical-pod-autoscaler app (disabled by default).
- Add `$.Values.providerIntegration.apps.cilium.enable` flag to enable Cilium HelmRelease (old flag `$.Values.providerIntegration.resourcesApi.ciliumHelmReleaseResourceEnabled` is deprecated).
- Add `$.Values.providerIntegration.apps.coreDns.enable` flag to enable CoreDns HelmRelease (old flag `$.Values.providerIntegration.resourcesApi.coreDnsHelmReleaseResourceEnabled` is deprecated).
- Add `$.Values.providerIntegration.apps.networkPolicies.enable` flag to enable Network policies HelmRelease (old flag `$.Values.providerIntegration.resourcesApi.networkPoliciesHelmReleaseResourceEnabled` is deprecated).
- Add `$.Values.providerIntegration.apps.verticalPodAutoscalerCrd.enable` flag to enable Network policies HelmRelease (old flag `$.Values.providerIntegration.resourcesApi.verticalPodAutoscalerCrdHelmReleaseResourceEnabled` is deprecated).
- Add `$.Values.internal.ephemeralConfiguration.apps` config, meant only for development and temporary problem mitigation purposes, and where version and catalog can be overridden for every app.

### Fixed

- Fix CoreDNS provider-specific config (it was incorrectly reading Cilium app config instead of CoreDNS app config).
- Fix `containerd` configuration file.

### Changed

- Move `.internal.localRegistryCache` to `.global.components.containerd.localRegistryCache` to publicly expose the settings.

## [0.23.0] - 2024-05-08

### Added

- Render `KubeadmConfig.spec.containerLinuxConfig.additionalConfig.storage.filesystems` for machine pool workers to be able to configure additional disks.

## [0.22.0] - 2024-05-07

### Added

- Allow to set SELinux mode through `global.components.selinux.mode`.

## [0.21.0] - 2024-05-07

### Added

- Allow to set data directory for etcd.

## [0.20.0] - 2024-05-07

### Added

- Allow to set cloud-config path.
- Add `mounts` and `diskSystem` as spec fields for `KubeadmControlPlane`.

### Changed

- Upgrade cilium-app to v0.24.0 (cilium 1.15.4).


## [0.19.0] - 2024-04-25

- Upgrade cilium-app to v0.23.0 in order to make Cilium ENI mode for CAPA usable (adds subnet and security group selection filters)
- Add OS image to cluster chart schema, so it can be used by cluster-\<provider\> apps.

## [0.18.0] - 2024-03-28

### Changed

- Update teleport node labels - add `ins=` label and remove `cluster=` label condition check, such that MC nodes have this label.

## [0.17.0] - 2024-03-28

### Changed

- Update network-policies-app to v0.1.0.
- Update cilium to v0.22.0. This version includes schemas and the extra-policies deletion job.

## [0.16.0] - 2024-03-26

### Changed

- Disable unnecessary systemd unit `sshkeys.service`. ([#136](https://github.com/giantswarm/cluster/pull/136))

## [0.15.0] - 2024-03-26

### Added

- Chart: Add `ip` to Kubelet node labels. ([#125](https://github.com/giantswarm/cluster/pull/131))
- Chart: Add `providerIntegration.apps.networkPolicies` to be able to add provider specific network-policies helm values.
- Chart: Add `global.apps.networkPolicies` to allow customers to change network-policies helm values.
- Chart: Add `cluster-test` HelmRepository.

## [0.14.0] - 2024-03-21

### Added

- Chart: Add `providerIntegration.controlPlane.kubeadmConfig.clusterConfiguration.apiServer.serviceAccountIssuer.templateName` to be able set API Service Account Issuer via template.
- Chart: Add `providerIntegration.apps.coredns` to be able to add provider specific coredns helm values.
- Chart: Add `providerIntegration.registry` to be able to set the container registry value via template.

### Changed

- Chart: Make `internal.advancedConfiguration.controlPlane.controllerManager.terminatedPodGCThreshold` configurable. ([#123](https://github.com/giantswarm/cluster/pull/123))

### Fixed

- Typo on role in Cleanup HelmReleases Hook Job role. ([#124](https://github.com/giantswarm/cluster/pull/124))

## [0.13.0] - 2024-03-06

### Added

- Cleanup HelmRelease Hook Job.
- Chart: Make admission plugins configurable. ([#118](https://github.com/giantswarm/cluster/pull/118))
  - Chart: Add `internal.advancedConfiguration.controlPlane.apiServer.additionalAdmissionPlugins`.
  - Chart: Add `internal.advancedConfiguration.controlPlane.apiServer.admissionConfiguration`.

### Changed

- Chart: Improve `enable-admission-plugins` rendering. ([#113](https://github.com/giantswarm/cluster/pull/113))
- Chart: Split `cluster.internal.kubeadm.files.kubernetes` into `cluster.internal.controlPlane.kubeadm.files.*`. ([#117](https://github.com/giantswarm/cluster/pull/117))
- Chart: Make `additionalAdmissionPlugins` a reusable definition. ([#120](https://github.com/giantswarm/cluster/pull/120))

## [0.12.0] - 2024-02-29

### Changed

- Update cilium-app to v0.21.0 in order to support Cilium ENI mode for CAPA

## [0.11.1] - 2024-02-29

### Changed

- Fix order of preKubeadmCommands for CAPA migration, custom must be placed before any preKubadmCommands.

## [0.11.0] - 2024-02-28

### Changed

- Apply API Server fairness settings using patches.
- Randomize etcd defragmentation start minute so they are staggered.
- Fix order of preKubeadmCommands for CAPA migration, custom must be placed before provider commands.

## [0.10.0] - 2024-02-22

### Added

- Add cilium HelmRelease (behind a flag which is disabled by default).
- Add network-policies HelmRelease and cluster-catalog HelmRepository (behind a flag which is disabled by default).
- Kubelet: Add `containerLogMaxSize` & `containerLogMaxFiles`. ([#92](https://github.com/giantswarm/cluster/pull/92))
- API Server: Make audit policy rules extendable. ([#93](https://github.com/giantswarm/cluster/pull/93))

## [0.9.1] - 2024-02-22

### Changed

- Kubeadm: Use `kubeletconfiguration` patch target. ([#97](https://github.com/giantswarm/cluster/pull/97))

## [0.9.0] - 2024-02-21

### Added

- Add default HelmRepositories (behind a flag which is disabled by default).
- Add vertical-pod-autoscaler-crd HelmRelease (behind a flag which is disabled by default).
- Add coredns HelmRelease (behind a flag which is disabled by default).
- Support prepending cluster name to file secret name

### Changed

- Set `--node-ip` kubelet argument also for joining control plane nodes. Other nodes already had this setting, and it is important if a node has multiple network interfaces (such as for Cilium ENI mode or AWS VPC CNI). Only the primary IP will be reported in the node status, resulting in `kubectl exec` and other tooling working correctly.
- Put API server priority and fairness configuration behind a flag that is disabled by default.

## [0.8.0] - 2024-02-09

### Added

- Add systemd unit and script to compute fairness values for k8s API server in controlplane.
- Add internal.advancedConfiguration.kubelet to configure system and k8s reserved resources.
- Add `rolloutBefore` config to Helm value to `.Values.internal.advancedConfiguration.controlPlane` to enable support for automatic node rollout/certificate renewal
- Add systemd unit and timer for hourly etcd defragmentation.

### Changed

- Overridden default audit rules as in Vintage clusters.

### Fixed

- Fix MachinePool templates, so that AWSMachinePool correctly performs rolling updates (ported from https://github.com/giantswarm/cluster-aws/pull/457).

## [0.7.1] - 2024-01-31

### Fixed

- Fix MachineHealthCheck annotation rendering when custom annotations are not set.

## [0.7.0] - 2024-01-30

### Changed

- Update Kubernetes version to v1.25.16.
- Update CI values to remove features that do not exist anymore in Kubernetes v1.25.

### Fixed

- Remove labels from test Helm template for provider-specific machine template spec that is used in the CI.

## [0.6.1] - 2024-01-26

### Fixed
- Quote all etcd extra args, so they are correctly set as strings.

## [0.6.0] - 2024-01-25

### Added

- Add `global.podSecurityStandards.enforced` value which sets `policy.giantswarm.io/psp-status: disabled` label on the Cluster CR.

## [0.5.0] - 2024-01-25

### Added
- Add `quotaBackendBytesGiB` etcd config to Helm value `.Values.internal.advancedConfiguration.etcd`.

## [0.4.0] - 2024-01-24

### Added

- Add custom `files` config to Helm value to `.Values.internal.advancedConfiguration`.
- Add custom `preKubeadmCommands` config to Helm value to `.Values.internal.advancedConfiguration`.
- Add custom `postKubeadmCommands` config to Helm value to `.Values.internal.advancedConfiguration`.

### Changed

- Move API server `extraCertificateSANs` Helm value to `.Values.internal.advancedConfiguration.controlPlane.apiServer`.
- Move API server `extraArgs` Helm value to `.Values.internal.advancedConfiguration.controlPlane.apiServer`.
- Move API server `etcdPrefix` Helm value to `.Values.internal.advancedConfiguration.controlPlane.apiServer`.
- Move API server `bindPort` Helm value to `.Values.internal.advancedConfiguration.controlPlane.apiServer`.
- Move advanced etcd config to `.Values.internal.advancedConfiguration.controlPlane.etcd`.
- Use `gsoci.azurecr.io` for `kubeadm` container images (ported from https://github.com/giantswarm/cluster-aws/pull/482).
- Use `gsoci.azurecr.io` for sandbox container image (pause container) (ported from https://github.com/giantswarm/cluster-aws/pull/482).

### Fixed

- Fix typo in sandbox container scheme (ported from https://github.com/giantswarm/cluster-aws/pull/486).

## [0.3.1] - 2024-01-23

### Fixed

- Fix "cluster.connectivity.proxy.noProxy" template to correctly render values from specified template.

## [0.3.0] - 2024-01-22

### Changed

- Align API for properties that can be set as pre-defined static values and/or via templates.
- Improve NO_PROXY template: rename to cluster.connectivity.proxy.noProxy, make it public and usable from other charts.

## [0.2.1] - 2024-01-17

### Added

- Add `global.controlPlane.apiServerPort` value, configuring the Load Balancer port for the API

## [0.2.0] - 2024-01-17

### Added

- Enable using cgroupv1 (ported from https://github.com/giantswarm/cluster-aws/pull/410).
- Add systemd unit for OS hardening (ported from cluster-aws).
- Add systemd units for preventing in-place Flatcar OS updates (ported from cluster-aws).
- Add systemd unit for configuring kubeadm service (ported from cluster-aws).
- Add systemd unit for configuring containerd service (ported from cluster-aws).
- Add systemd unit for configuring audit-rules service (ported from cluster-aws).
- Add missing kubelet configuration to align it with vintage config (ported from https://github.com/giantswarm/cluster-aws/pull/468).
- Add /var/lib/kubelet as a default directory on all nodes.
- Add missing API server service-cluster-ip-range CLI argument 🙈.
- Add missing API server extra volumes.

### Changed

- Support longer node pool names and allow dashes (ported from https://github.com/giantswarm/cluster-aws/pull/429).
- Use KubeletConfiguration file instead of a bash script (ported from https://github.com/giantswarm/cluster-aws/pull/427).
- Update kubernetes version to 1.24.16.
- Enable Teleport by default.
- Update Teleport version to 14.1.3.
- Change JSON schema for systemd unit contents from string to object with explicitly defined fields.
- Render all SSH config conditionally behind a bastion flag.

### Fixed
- Fixed rendering of timesyncd configuration.
- Fix proxy Helm values schema.
- Fix API server timeoutForControlPlane config value.

## [0.1.2] - 2023-12-26

### Fixed

- Fix a typo in app label deprecation notice.

## [0.1.1] - 2023-12-21

### Added

- Add Helm value for specifying the provider name.
- Render `app: cluster-<provider>` label instead of `app: cluster` label.

### Fixed

- Fixed containerd configuration for newer flatcar versions.

## [0.1.0] - 2023-12-19

### Added

- Add Cluster resource template.
- Add KubeadmControlPlane resource template.
- Add MachineHealthCheck resource template.
- Add Flatcar configuration of systemd units and storage (filesystems and directories) in KubeadmControlPlane.
- Add Kubernetes API server configuration in KubeadmControlPlane.
- Add Kubernetes controller manager configuration in KubeadmControlPlane.
- Add Kubernetes scheduler configuration in KubeadmControlPlane.
- Add etcd configuration in KubeadmControlPlane.
- Add cluster networking configuration in KubeadmControlPlane.
- Add kubeadm init configuration in KubeadmControlPlane.
- Add kubeadm join configuration in KubeadmControlPlane.
- Add files configuration in KubeadmControlPlane.
- Add containerd configuration.
- Add Kubernetes audit policy.
- Add sshd configuration file.
- Add OIDC certificate configuration.
- Add kernel hardening configuration file.
- Add HTTP proxy configuration file
- Add timesyncd configuration file.
- Add teleport configuration file.
- Add required configuration and files for kubelet graceful shutdown.
- Add pre-kubeadm configuration in KubeadmControlPlane (commands that run before kubeadm).
- Add post-kubeadm configuration in KubeadmControlPlane (commands that run after kubeadm).
- Add users configuration in KubeadmControlPlane.
- Add control plane replicas configuration in KubeadmControlPlane.
- Add MachinePool resource template.
- Add KubeadmConfig resource template.
- Add Flatcar configuration of systemd units and storage (filesystems and directories) in MachinePool's KubeadmConfig.
- Add kubeadm init configuration in MachinePool's KubeadmConfig.
- Add kubeadm join configuration in MachinePool's KubeadmConfig.
- Add files configuration in MachinePool's KubeadmConfig.
- Add pre-kubeadm configuration in MachinePool's KubeadmConfig (commands that run before kubeadm).
- Add post-kubeadm configuration in MachinePool's KubeadmConfig (commands that run after kubeadm).
- Add users configuration in MachinePool's KubeadmConfig.
- Add bastion MachineDeployment resource template.
- Add bastion KubeadmConfigTemplate resource template.
- Add Flatcar configuration of systemd units in bastion KubeadmConfigTemplate.
- Add pre-kubeadm configuration (commands that run before kubeadm) in bastion KubeadmConfigTemplate.
- Add files configuration in bastion KubeadmConfigTemplate.
- Add users configuration in bastion KubeadmConfigTemplate.
- Expose much of the above configuration to be configurable via Helm values.
- Add JSON schema for Helm values.
- Add docs generation for Helm values schema.
- Use same Circle CI and GitHub actions like in provider-specific cluster-<provider> apps.
- Add app-build-suite config.
- Add same Makefile like in provider-specific cluster-<provider> apps.

### Changed

- Update and clean up the template repo.

[Unreleased]: https://github.com/giantswarm/cluster/compare/v9.7.0...HEAD
[9.7.0]: https://github.com/giantswarm/cluster/compare/v9.6.0...v9.7.0
[9.6.0]: https://github.com/giantswarm/cluster/compare/v9.5.0...v9.6.0
[9.5.0]: https://github.com/giantswarm/cluster/compare/v9.4.0...v9.5.0
[9.4.0]: https://github.com/giantswarm/cluster/compare/v9.3.0...v9.4.0
[9.3.0]: https://github.com/giantswarm/cluster/compare/v9.2.0...v9.3.0
[9.2.0]: https://github.com/giantswarm/cluster/compare/v9.1.0...v9.2.0
[9.1.0]: https://github.com/giantswarm/cluster/compare/v9.0.2...v9.1.0
[9.0.2]: https://github.com/giantswarm/cluster/compare/v9.0.1...v9.0.2
[9.0.1]: https://github.com/giantswarm/cluster/compare/v9.0.0...v9.0.1
[9.0.0]: https://github.com/giantswarm/cluster/compare/v8.4.2...v9.0.0
[8.4.2]: https://github.com/giantswarm/cluster/compare/v8.4.1...v8.4.2
[8.4.1]: https://github.com/giantswarm/cluster/compare/v8.4.0...v8.4.1
[8.4.0]: https://github.com/giantswarm/cluster/compare/v8.3.2...v8.4.0
[8.3.2]: https://github.com/giantswarm/cluster/compare/v8.3.1...v8.3.2
[8.3.1]: https://github.com/giantswarm/cluster/compare/v8.3.0...v8.3.1
[8.3.0]: https://github.com/giantswarm/cluster/compare/v8.2.0...v8.3.0
[8.2.0]: https://github.com/giantswarm/cluster/compare/v8.1.0...v8.2.0
[8.1.0]: https://github.com/giantswarm/cluster/compare/v8.0.0...v8.1.0
[8.0.0]: https://github.com/giantswarm/cluster/compare/v7.0.0...v8.0.0
[7.0.0]: https://github.com/giantswarm/cluster/compare/v6.8.0...v7.0.0
[6.8.0]: https://github.com/giantswarm/cluster/compare/v6.7.0...v6.8.0
[6.7.0]: https://github.com/giantswarm/cluster/compare/v6.6.0...v6.7.0
[6.6.0]: https://github.com/giantswarm/cluster/compare/v6.5.0...v6.6.0
[6.5.0]: https://github.com/giantswarm/cluster/compare/v6.4.0...v6.5.0
[6.4.0]: https://github.com/giantswarm/cluster/compare/v6.3.0...v6.4.0
[6.3.0]: https://github.com/giantswarm/cluster/compare/v6.2.0...v6.3.0
[6.2.0]: https://github.com/giantswarm/cluster/compare/v6.1.0...v6.2.0
[6.1.0]: https://github.com/giantswarm/cluster/compare/v6.0.0...v6.1.0
[6.0.0]: https://github.com/giantswarm/cluster/compare/v5.3.1...v6.0.0
[5.3.1]: https://github.com/giantswarm/cluster/compare/v5.3.0...v5.3.1
[5.3.0]: https://github.com/giantswarm/cluster/compare/v5.2.0...v5.3.0
[5.2.0]: https://github.com/giantswarm/cluster/compare/v5.1.2...v5.2.0
[5.1.2]: https://github.com/giantswarm/cluster/compare/v5.1.1...v5.1.2
[5.1.1]: https://github.com/giantswarm/cluster/compare/v5.1.0...v5.1.1
[5.1.0]: https://github.com/giantswarm/cluster/compare/v5.0.0...v5.1.0
[5.0.0]: https://github.com/giantswarm/cluster/compare/v4.6.0...v5.0.0
[4.6.0]: https://github.com/giantswarm/cluster/compare/v4.5.1...v4.6.0
[4.5.1]: https://github.com/giantswarm/cluster/compare/v4.5.0...v4.5.1
[4.5.0]: https://github.com/giantswarm/cluster/compare/v4.4.1...v4.5.0
[4.4.1]: https://github.com/giantswarm/cluster/compare/v4.4.0...v4.4.1
[4.4.0]: https://github.com/giantswarm/cluster/compare/v4.3.0...v4.4.0
[4.3.0]: https://github.com/giantswarm/cluster/compare/v4.2.0...v4.3.0
[4.2.0]: https://github.com/giantswarm/cluster/compare/v4.1.0...v4.2.0
[4.1.0]: https://github.com/giantswarm/cluster/compare/v4.0.3...v4.1.0
[4.0.3]: https://github.com/giantswarm/cluster/compare/v4.0.2...v4.0.3
[4.0.2]: https://github.com/giantswarm/cluster/compare/v4.0.1...v4.0.2
[4.0.1]: https://github.com/giantswarm/cluster/compare/v4.0.0...v4.0.1
[4.0.0]: https://github.com/giantswarm/cluster/compare/v3.0.1...v4.0.0
[3.0.1]: https://github.com/giantswarm/cluster/compare/v3.0.0...v3.0.1
[3.0.0]: https://github.com/giantswarm/cluster/compare/v2.6.2...v3.0.0
[2.6.2]: https://github.com/giantswarm/cluster/compare/v2.6.1...v2.6.2
[2.6.1]: https://github.com/giantswarm/cluster/compare/v2.6.0...v2.6.1
[2.6.0]: https://github.com/giantswarm/cluster/compare/v2.5.0...v2.6.0
[2.5.0]: https://github.com/giantswarm/cluster/compare/v2.4.0...v2.5.0
[2.4.0]: https://github.com/giantswarm/cluster/compare/v2.3.0...v2.4.0
[2.3.0]: https://github.com/giantswarm/cluster/compare/v2.2.1...v2.3.0
[2.2.1]: https://github.com/giantswarm/cluster/compare/v2.2.0...v2.2.1
[2.2.0]: https://github.com/giantswarm/cluster/compare/v2.1.1...v2.2.0
[2.1.1]: https://github.com/giantswarm/cluster/compare/v2.1.0...v2.1.1
[2.1.0]: https://github.com/giantswarm/cluster/compare/v2.0.1...v2.1.0
[2.0.1]: https://github.com/giantswarm/cluster/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/giantswarm/cluster/compare/v1.7.0...v2.0.0
[1.7.0]: https://github.com/giantswarm/cluster/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/giantswarm/cluster/compare/v1.5.2...v1.6.0
[1.5.2]: https://github.com/giantswarm/cluster/compare/v1.5.1...v1.5.2
[1.5.1]: https://github.com/giantswarm/cluster/compare/v1.5.0...v1.5.1
[1.5.0]: https://github.com/giantswarm/cluster/compare/v1.4.1...v1.5.0
[1.4.1]: https://github.com/giantswarm/cluster/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/giantswarm/cluster/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/giantswarm/cluster/compare/v1.2.2...v1.3.0
[1.2.2]: https://github.com/giantswarm/cluster/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/giantswarm/cluster/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/giantswarm/cluster/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/giantswarm/cluster/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/giantswarm/cluster/compare/v0.36.0...v1.0.0
[0.36.0]: https://github.com/giantswarm/cluster/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/giantswarm/cluster/compare/v0.34.1...v0.35.0
[0.34.1]: https://github.com/giantswarm/cluster/compare/v0.34.0...v0.34.1
[0.34.0]: https://github.com/giantswarm/cluster/compare/v0.33.2...v0.34.0
[0.33.2]: https://github.com/giantswarm/cluster/compare/v0.33.1...v0.33.2
[0.33.1]: https://github.com/giantswarm/cluster/compare/v0.33.0...v0.33.1
[0.33.0]: https://github.com/giantswarm/cluster/compare/v0.32.0...v0.33.0
[0.32.0]: https://github.com/giantswarm/cluster/compare/v0.31.4...v0.32.0
[0.31.4]: https://github.com/giantswarm/cluster/compare/v0.31.3...v0.31.4
[0.31.3]: https://github.com/giantswarm/cluster/compare/v0.31.2...v0.31.3
[0.31.2]: https://github.com/giantswarm/cluster/compare/v0.31.1...v0.31.2
[0.31.1]: https://github.com/giantswarm/cluster/compare/v0.31.0...v0.31.1
[0.31.0]: https://github.com/giantswarm/cluster/compare/v0.30.1...v0.31.0
[0.30.1]: https://github.com/giantswarm/cluster/compare/v0.30.0...v0.30.1
[0.30.0]: https://github.com/giantswarm/cluster/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/giantswarm/cluster/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/giantswarm/cluster/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/giantswarm/cluster/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/giantswarm/cluster/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/giantswarm/cluster/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/giantswarm/cluster/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/giantswarm/cluster/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/giantswarm/cluster/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/giantswarm/cluster/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/giantswarm/cluster/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/giantswarm/cluster/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/giantswarm/cluster/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/giantswarm/cluster/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/giantswarm/cluster/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/giantswarm/cluster/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/giantswarm/cluster/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/giantswarm/cluster/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/giantswarm/cluster/compare/v0.11.1...v0.12.0
[0.11.1]: https://github.com/giantswarm/cluster/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/giantswarm/cluster/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/giantswarm/cluster/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/giantswarm/cluster/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/giantswarm/cluster/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/giantswarm/cluster/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/giantswarm/cluster/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/giantswarm/cluster/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/giantswarm/cluster/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/giantswarm/cluster/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/giantswarm/cluster/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/giantswarm/cluster/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/giantswarm/cluster/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/giantswarm/cluster/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/giantswarm/cluster/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/giantswarm/cluster/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/giantswarm/cluster/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/giantswarm/cluster/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/giantswarm/cluster/releases/tag/v0.1.0
