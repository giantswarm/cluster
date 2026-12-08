package components

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/giantswarm/cluster/helm/cluster/tests/helm"
	"github.com/giantswarm/cluster/helm/cluster/tests/yq"
)

// Apps get the cluster name in their values, and their values schemas require it to be a string.
// A cluster name that YAML reads as another type, such as one made only of digits, must still
// arrive as a string.
var _ = Describe("cluster name in app values", func() {
	type appValue struct {
		appName  string
		appKey   string
		path     string
		kamajiCP bool
	}

	appValues := []appValue{
		{appName: "cert-manager-crossplane-resources", appKey: "certManagerCrossplaneResources", path: ".clusterName"},
		{appName: "cluster-autoscaler", appKey: "clusterAutoscaler", path: ".clusterID"},
		{appName: "cluster-autoscaler-crossplane-resources", appKey: "clusterAutoscalerCrossplaneResources", path: ".cluster.name"},
		{appName: "external-dns", appKey: "externalDns", path: ".txtPrefix"},
		{appName: "external-dns-crossplane-resources", appKey: "externalDnsCrossplaneResources", path: ".clusterName"},
		{appName: "kamaji-etcd", appKey: "kamajiEtcd", path: ".datastore.name", kamajiCP: true},
		{appName: "observability-bundle", appKey: "observabilityBundle", path: ".clusterID"},
		{appName: "security-bundle", appKey: "securityBundle", path: ".clusterID"},
	}

	render := func(valuesFile, name string) string {
		args := []string{
			"--set", "providerIntegration.useReleases=false",
			"--set-string", "global.metadata.name=" + name,
		}
		for _, app := range appValues {
			args = append(args, "--set", "providerIntegration.apps."+app.appKey+".enable=true")
		}
		return helm.Template(helm.GetClusterChartDir(), valuesFile, "org-giantswarm", name, args...)
	}

	DescribeTable("passes the cluster name as a string",
		func(name string) {
			manifests := map[bool]string{
				false: render("ci-values.yaml", name),
				true:  render("test-kamaji-control-plane-values.yaml", name),
			}

			// Collect every app before asserting, so a failure lists all apps that get it wrong.
			got := map[string]string{}
			want := map[string]string{}
			for _, app := range appValues {
				key := app.appName + " " + app.path
				query := `select(.kind=="ConfigMap" and .metadata.name=="` + name + `-` + app.appName + `-user-values") | .data.values | from_yaml | ` + app.path
				tag := strings.TrimSpace(yq.Run(manifests[app.kamajiCP], query+` | tag`))
				value := strings.TrimSpace(yq.Run(manifests[app.kamajiCP], query))
				got[key] = tag + " " + value
				want[key] = "!!str " + name
			}
			Expect(got).To(Equal(want))
		},
		Entry("a plain name", "awesome"),
		Entry("a name made only of digits", "12345"),
		Entry("a name with a leading zero", "0123"),
		Entry("a name YAML reads as a float", "1e3"),
		Entry("a name YAML reads as a bool", "true"),
	)
})
