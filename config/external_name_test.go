package config

import "testing"

func TestPostgresExternalNameConfigs(t *testing.T) {
	tests := []struct {
		resource string
		field    string
		computed bool
	}{
		{resource: "databricks_postgres_project", field: "project_id"},
		{resource: "databricks_postgres_branch", field: "branch_id"},
		{resource: "databricks_postgres_endpoint", field: "endpoint_id"},
		{resource: "databricks_postgres_role", field: "role_id", computed: true},
		{resource: "databricks_postgres_database", field: "database_id", computed: true},
		{resource: "databricks_postgres_catalog", field: "catalog_id"},
		{resource: "databricks_postgres_cdf_config", field: "cdf_config_id", computed: true},
		// {resource: "databricks_postgres_data_api", field: "name", computed: true},
		{resource: "databricks_postgres_snapshot_schedule", field: "name", computed: true},
		{resource: "databricks_postgres_synced_table", field: "synced_table_id"},
	}

	for _, tc := range tests {
		t.Run(tc.resource, func(t *testing.T) {
			en, ok := TerraformPluginFrameworkExternalNameConfigs[tc.resource]
			if !ok {
				t.Fatal("external-name config not registered")
			}

			base := map[string]any{}
			en.SetIdentifierArgumentFn(base, "example-id")
			if base[tc.field] != "example-id" {
				t.Fatalf("identifier field %q not set: %v", tc.field, base)
			}

			got, err := en.GetExternalNameFn(map[string]any{tc.field: "example-id"})
			if err != nil || got != "example-id" {
				t.Fatalf("external name: got %q, err %v", got, err)
			}

			attributes := en.TFPluginFrameworkOptions.ComputedIdentifierAttributes
			if tc.computed && (len(attributes) != 1 || attributes[0] != tc.field) {
				t.Fatalf("computed identifier attributes = %v, want [%s]", attributes, tc.field)
			}
			if !tc.computed && len(attributes) != 0 {
				t.Fatalf("required identifier must not be marked computed: %v", attributes)
			}
		})
	}
}
