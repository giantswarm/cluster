package components

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/giantswarm/cluster/helm/cluster/tests/helm"
	"github.com/giantswarm/cluster/helm/cluster/tests/yq"
)

// The cluster-probes chart's values schema requires apiServerPort to be an integer, so a quoted
// port makes its HelmRelease fail to install.
var _ = Describe("cluster-probes values", func() {
	const valuesQuery = `select(.kind=="ConfigMap" and .metadata.name=="awesome-cluster-probes-user-values") | .data.values`

	render := func(args ...string) string {
		args = append([]string{
			"--set", "providerIntegration.useReleases=false",
			"--set", "providerIntegration.apps.clusterProbes.enable=true",
		}, args...)
		return yq.Run(helm.Template(helm.GetClusterChartDir(), "ci-values.yaml", "org-giantswarm", "awesome", args...), valuesQuery)
	}

	It("passes the default API server port as an integer", func() {
		values := render()
		Expect(yq.Run(values, `.apiServerPort | tag`)).To(Equal("!!int\n"))
		Expect(yq.Run(values, `.apiServerPort`)).To(Equal("6443\n"))
	})

	It("passes a custom API server port as an integer", func() {
		values := render("--set", "global.controlPlane.apiServerPort=443")
		Expect(yq.Run(values, `.apiServerPort | tag`)).To(Equal("!!int\n"))
		Expect(yq.Run(values, `.apiServerPort`)).To(Equal("443\n"))
	})
})
