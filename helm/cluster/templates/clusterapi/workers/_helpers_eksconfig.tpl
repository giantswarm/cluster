{{/*
    EKSConfig (Ignition format) for Flatcar worker nodes of EKS clusters.

    EKS has no kubeadm, so the Flatcar worker configuration that the KubeadmConfig carries is
    rendered here for CAPA's EKSConfig instead. It comes from the same values and helpers:

    - files, pre and post commands are the KubeadmConfig ones, without the kubeadm specific parts,
    - the systemd units, directories and filesystems of the Container Linux Config become a Butane
      config (flatcar variant), which CAPA transpiles to Ignition,
    - the kubelet configuration patch becomes `kubelet.config`, which CAPA merges on top of its
      defaults,
    - the kubelet arguments, node labels and taints of the join configuration become `kubelet.flags`.

    All templates are rendered with the root context and $.nodePool set to the node pool.
*/}}

{{/* Whether a node pool gets an EKSConfig: all pools except those that run Amazon Linux 2023 */}}
{{- define "cluster.internal.workers.eksConfig.enabled" -}}
{{- if and $.Values.providerIntegration.workers.eksConfig.enabled (ne ($.nodePool.config.os | default "flatcar") "al2023") -}}
true
{{- end -}}
{{- end -}}

{{- define "cluster.internal.workers.eksConfig.name" -}}
{{ include "cluster.resource.name" $ }}-{{ $.nodePool.name }}-{{ include "cluster.internal.workers.eksConfig.spec.hash" $ }}
{{- end -}}

{{- define "cluster.internal.workers.eksConfig.spec.hash" -}}
{{ $spec := include "cluster.internal.workers.eksConfig.spec" $ }}{{ regexReplaceAll `^\s*#.*$` $spec "" | sha256sum | trunc 5 }}
{{- end -}}

{{- define "cluster.internal.workers.eksConfig.spec" }}
format: ignition
ignition:
  butaneConfig:
    strict: true
    additionalConfig: |-
      {{- include "cluster.internal.workers.eksConfig.butane" $ | nindent 6 }}
kubelet:
  config:
    {{- include "cluster.internal.workers.eksConfig.kubelet.config" $ | nindent 4 }}
  flags:
  {{- range $flag := include "cluster.internal.workers.eksConfig.kubelet.flags" $ | fromYamlArray }}
  - {{ $flag | quote }}
  {{- end }}
{{- $preCommands := include "cluster.internal.workers.eksConfig.preBootstrapCommands" $ | fromYamlArray }}
{{- if $preCommands }}
preBootstrapCommands:
{{- toYaml $preCommands | nindent 0 }}
{{- end }}
{{- $postCommands := include "cluster.internal.workers.kubeadm.postKubeadmCommands" $ | fromYamlArray }}
{{- if $postCommands }}
postBootstrapCommands:
{{- toYaml $postCommands | nindent 0 }}
{{- end }}
files:
{{- toYaml (include "cluster.internal.workers.eksConfig.files" $ | fromYamlArray) | nindent 0 }}
{{- end }}

{{/* Butane twin of the Container Linux Config in `cluster.internal.workers.kubeadm.ignition` */}}
{{- define "cluster.internal.workers.eksConfig.butane" }}
variant: flatcar
version: 1.1.0
{{- if include "cluster.internal.kubeadm.users" $ }}
passwd:
  users:
  - name: giantswarm
    groups:
    - sudo
{{- end }}
systemd:
  units:
  {{- $_ := set $ "nodeRole" "worker" }}
  {{- include "cluster.internal.kubeadm.ignition.containerLinuxConfig.additionalConfig.systemd.units.os" $ | indent 2 }}
  {{- include "cluster.internal.kubeadm.ignition.containerLinuxConfig.additionalConfig.systemd.units.ntpd" $ | indent 2 }}
  {{- include "cluster.internal.workers.eksConfig.butane.systemd.units.kubernetes" $ | indent 2 }}
  {{- include "cluster.internal.kubeadm.ignition.containerLinuxConfig.additionalConfig.systemd.units.teleport-init" $ | indent 2 }}
  {{- include "cluster.internal.kubeadm.ignition.containerLinuxConfig.additionalConfig.systemd.units.teleport" $ | indent 2 }}
  {{- include "cluster.internal.workers.kubeadm.ignition.containerLinuxConfig.additionalConfig.systemd.units" $ | indent 2 }}
storage:
  directories:
  {{- include "cluster.internal.kubeadm.ignition.containerLinuxConfig.additionalConfig.storage.directorties.default" $ | indent 2 }}
  {{- include "cluster.internal.workers.kubeadm.ignition.containerLinuxConfig.additionalConfig.storage.directories" $ | indent 2 }}
  {{- $filesystems := list }}
  {{- with ((((($.Values.providerIntegration.kubeadmConfig).ignition).containerLinuxConfig).additionalConfig).storage).filesystems }}
  {{- $filesystems = concat $filesystems . }}
  {{- end }}
  {{- with (((((($.Values.providerIntegration.workers).kubeadmConfig).ignition).containerLinuxConfig).additionalConfig).storage).filesystems }}
  {{- $filesystems = concat $filesystems . }}
  {{- end }}
  {{- if $filesystems }}
  filesystems:
  {{- range $filesystems }}
  {{- with .mount }}
  - device: {{ .device }}
    format: {{ .format }}
    {{- if hasKey . "wipeFilesystem" }}
    wipe_filesystem: {{ .wipeFilesystem }}
    {{- end }}
    {{- if .label }}
    label: {{ .label }}
    {{- end }}
    {{- if .uuid }}
    uuid: {{ .uuid }}
    {{- end }}
    {{- if .options }}
    options:
    {{- range $option := .options }}
    - {{ $option }}
    {{- end }}
    {{- end }}
  {{- end }}
  {{- end }}
  {{- end }}
{{- end }}

{{/*
    The containerd and audit units of `...systemd.units.kubernetes`. The kubeadm.service drop-in is
    left out, and so are the empty contents of containerd.service, which would replace the unit.
*/}}
{{- define "cluster.internal.workers.eksConfig.butane.systemd.units.kubernetes" }}
- name: containerd.service
  enabled: true
  dropins:
  - name: 10-change-cgroup.conf
    contents: |
      [Service]
      CPUAccounting=true
      MemoryAccounting=true
      Slice=kubereserved.slice
{{- if $.Values.global.components.auditd.enabled }}
- name: audit-rules.service
  enabled: true
  dropins:
  - name: 10-wait-for-containerd.conf
    contents: |
      [Service]
      ExecStartPre=/bin/bash -c "while [ ! -f /etc/audit/rules.d/containerd.rules ]; do echo 'Waiting for /etc/audit/rules.d/containerd.rules to be written' && sleep 1; done"
      Restart=on-failure
{{- else }}
- name: auditd.service
  enabled: false
{{- end }}
{{- end }}

{{/* The kubelet configuration patch of the KubeadmConfig, with the node pool's `maxPods` if set */}}
{{- define "cluster.internal.workers.eksConfig.kubelet.config" }}
{{- $_ := include "cluster.internal.get-internal-values" $ }}
{{- $config := tpl ($.Files.Get "files/etc/kubernetes/patches/kubeletconfiguration.yaml") $ | fromYaml }}
{{- with $.nodePool.config.maxPods }}
{{- $_ := set $config "maxPods" (int .) }}
{{- end }}
{{- $config | toYaml }}
{{- end }}

{{/*
    Kubelet flags from the join configuration. The EKSConfig sets the cgroup driver, cloud provider,
    node IP and node name itself. Flags can refer to the Flatcar metadata environment variables like the
    join configuration does, since kubelet runs with them.
*/}}
{{- define "cluster.internal.workers.eksConfig.kubelet.flags" }}
{{- $joinConfiguration := include "cluster.internal.workers.kubeadm.joinConfiguration" $ | fromYaml }}
{{- range $arg := $joinConfiguration.nodeRegistration.kubeletExtraArgs }}
{{- if not (has $arg.name (list "cgroup-driver" "cloud-provider" "cloud-config" "node-ip")) }}
- --{{ $arg.name }}={{ $arg.value }}
{{- end }}
{{- end }}
{{- with $joinConfiguration.nodeRegistration.taints }}
{{- $taints := list }}
{{- range . }}
{{- $taints = append $taints (printf "%s%s:%s" .key (ternary (printf "=%s" (toString .value)) "" (hasKey . "value")) .effect) }}
{{- end }}
- --register-with-taints={{ join "," $taints }}
{{- end }}
{{- end }}

{{/* Pre-kubeadm commands without the commands that prepare the kubeadm configuration */}}
{{- define "cluster.internal.workers.eksConfig.preBootstrapCommands" }}
{{- range $command := include "cluster.internal.workers.kubeadm.preKubeadmCommands" $ | fromYamlArray }}
{{- if not (contains "/etc/kubeadm.yml" $command) }}
- {{ $command | quote }}
{{- end }}
{{- end }}
{{- end }}

{{/* Worker files without the kubeadm kubelet configuration patch, which goes to `kubelet.config` */}}
{{- define "cluster.internal.workers.eksConfig.files" }}
{{- range $file := include "cluster.internal.workers.kubeadm.files" $ | fromYamlArray }}
{{- if ne $file.path "/etc/kubernetes/patches/kubeletconfiguration.yaml" }}
- {{ toYaml $file | nindent 2 | trim }}
{{- end }}
{{- end }}
{{- if include "cluster.internal.kubeadm.users" $ }}
- path: /etc/sudoers.d/giantswarm
  permissions: "0440"
  content: |
    giantswarm ALL=(ALL) NOPASSWD:ALL
{{- end }}
{{- end }}
