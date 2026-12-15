package group

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/glalanne/provider-databricks/config/common"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("databricks_group", func(r *config.Resource) {
		r.ShortGroup = "security"
		r.TerraformCustomDiff = common.DropComputedProviderConfigDiff
	})
}
