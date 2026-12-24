package clusterapi

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/giantswarm/cluster/helm/cluster/tests/helm"
	"github.com/giantswarm/cluster/helm/cluster/tests/yq"
)

var _ = Describe("EKSConfig for Flatcar worker nodes", func() {
	var manifests string

	BeforeEach(func() {
		manifests = helm.Template(
			helm.GetClusterChartDir(),
			"test-eksconfig-values.yaml",
			"org-giantswarm",
			"ekstest",
			"--set", "providerIntegration.useReleases=false",
		)
	})

	It("renders an EKSConfig only for node pools that do not run Amazon Linux 2023", func() {
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .metadata.annotations["machine-pool.giantswarm.io/name"]`)).
			To(Equal("awesome-flat0\n"))
		Expect(yq.Run(manifests, `select(.kind=="KubeadmConfig") | .metadata.name`)).To(BeEmpty())
	})

	It("uses the Ignition format with a Butane config of the Container Linux Config units", func() {
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.format`)).To(Equal("ignition\n"))

		butane := yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.ignition.butaneConfig.additionalConfig`)
		Expect(butane).To(ContainSubstring("variant: flatcar"))
		Expect(butane).To(ContainSubstring("name: update-engine.service"))
		Expect(butane).To(ContainSubstring("name: containerd.service"))
		Expect(butane).To(ContainSubstring("name: var-lib.mount"))
		Expect(butane).To(ContainSubstring("wipe_filesystem: true"))
		Expect(butane).NotTo(ContainSubstring("kubeadm.service"))

		// The units and filesystems must be valid YAML in the Butane schema.
		Expect(yq.Run(butane, `.storage.filesystems[0].device`)).To(Equal("/dev/xvdd\n"))
		Expect(yq.Run(butane, `.systemd.units[] | select(.name=="containerd.service") | has("contents")`)).To(Equal("false\n"))
	})

	It("moves the kubelet configuration patch to kubelet.config", func() {
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.kubelet.config.kind`)).To(Equal("KubeletConfiguration\n"))
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.kubelet.config.kubeReservedCgroup`)).To(Equal("/kubereserved.slice\n"))
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.files[] | select(.path=="/etc/kubernetes/patches/kubeletconfiguration.yaml") | .path`)).To(BeEmpty())
	})

	It("keeps the kubelet default of 110 pods when the node pool sets no maxPods", func() {
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.kubelet.config | has("maxPods")`)).To(Equal("false\n"))
	})

	It("sets the node pool's maxPods in kubelet.config", func() {
		manifests := helm.Template(
			helm.GetClusterChartDir(),
			"test-eksconfig-values.yaml",
			"org-giantswarm",
			"ekstest",
			"--set", "providerIntegration.useReleases=false",
			"--set", "global.nodePools.flat0.maxPods=150",
		)
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.kubelet.config.maxPods`)).To(Equal("150\n"))
	})

	It("turns the join configuration into kubelet flags", func() {
		flags := yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.kubelet.flags[]`)
		Expect(flags).To(ContainSubstring("--node-labels=ip=${COREOS_EC2_IPV4_LOCAL},role=worker,giantswarm.io/machine-pool=awesome-flat0,label=flatcar\n"))
		Expect(flags).To(ContainSubstring("--register-with-taints=dedicated=flatcar:NoSchedule\n"))
		Expect(flags).NotTo(ContainSubstring("--node-ip"))
		Expect(flags).NotTo(ContainSubstring("--cloud-provider"))
		Expect(flags).NotTo(ContainSubstring("--cgroup-driver"))
	})

	It("keeps files and commands, without the kubeadm specific ones", func() {
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.files[] | select(.path=="/etc/sysctl.d/90-node-pool.conf") | .content`)).
			To(ContainSubstring("vm.max_map_count = 262144"))
		Expect(yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.files[] | select(.path=="/etc/containerd/config.toml") | .contentFrom.secret.key`)).
			To(Equal("config.toml\n"))

		commands := yq.Run(manifests, `select(.kind=="EKSConfig") | .spec.preBootstrapCommands[]`)
		Expect(commands).To(ContainSubstring("systemctl restart containerd"))
		Expect(commands).NotTo(ContainSubstring("kubeadm.yml"))
	})
})
