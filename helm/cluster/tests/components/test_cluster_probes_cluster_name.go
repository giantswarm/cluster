package components

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/giantswarm/cluster/helm/cluster/tests/helm"
	"github.com/giantswarm/cluster/helm/cluster/tests/yq"
)

// The cluster-probes chart's values schema requires clusterName to be a string. A cluster name
// that YAML reads as another type, such as one made only of digits, must still arrive as a string.
var _ = Describe("cluster-probes clusterName", func() {
	render := func(name string) string {
		manifests := helm.Template(
			helm.GetClusterChartDir(),
			"ci-values.yaml",
			"org-giantswarm",
			name,
			"--set", "providerIntegration.useReleases=false",
			"--set", "providerIntegration.apps.clusterProbes.enable=true",
			"--set-string", "global.metadata.name="+name,
		)
		return yq.Run(manifests, `select(.kind=="ConfigMap" and .metadata.name=="`+name+`-cluster-probes-user-values") | .data.values`)
	}

	It("passes the cluster name as a string", func() {
		values := render("awesome")
		Expect(yq.Run(values, `.clusterName | tag`)).To(Equal("!!str\n"))
		Expect(yq.Run(values, `.clusterName`)).To(Equal("awesome\n"))
	})

	It("passes an all-digit cluster name as a string", func() {
		values := render("12345")
		Expect(yq.Run(values, `.clusterName | tag`)).To(Equal("!!str\n"))
		Expect(yq.Run(values, `.clusterName`)).To(Equal("12345\n"))
	})
})
