package postgres_database

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("databricks_postgres_database", func(r *config.Resource) {
		r.ShortGroup = "postgres"
		r.MarkAsRequired("role")

		r.References["parent"] = config.Reference{
			TerraformName: "databricks_postgres_branch",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("name",true)`,
		}

		r.References["spec.role"] = config.Reference{
			TerraformName: "databricks_postgres_role",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("name",true)`,
		}
	})
}
