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

	DescribeTable("passes the cluster name as a string",
		func(name string) {
			values := render(name)
			Expect(yq.Run(values, `.clusterName | tag`)).To(Equal("!!str\n"))
			Expect(yq.Run(values, `.clusterName`)).To(Equal(name + "\n"))
		},
		Entry("a plain name", "awesome"),
		Entry("a name made only of digits", "12345"),
		Entry("a name with a leading zero", "0123"),
		Entry("a name YAML reads as a float", "1e3"),
		Entry("a name YAML reads as a bool", "true"),
	)
})
