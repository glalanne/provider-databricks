package postgres_database

import (
	"reflect"
	"slices"
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"

	cluster "github.com/glalanne/provider-databricks/apis/cluster/postgres/v1beta1"
	namespaced "github.com/glalanne/provider-databricks/apis/namespaced/postgres/v1beta1"
	namespacedconfig "github.com/glalanne/provider-databricks/config/namespaced/postgres_database"
)

func TestPostgresDatabaseRoleAcceptsReferences(t *testing.T) {
	for name, typ := range map[string]reflect.Type{
		"cluster":    reflect.TypeOf(cluster.PostgresDatabaseSpecParameters{}),
		"namespaced": reflect.TypeOf(namespaced.PostgresDatabaseSpecParameters{}),
	} {
		t.Run(name, func(t *testing.T) {
			field, ok := typ.FieldByName("Role")
			if !ok {
				t.Fatal("role field not found")
			}
			if got := field.Tag.Get("json"); got != "role,omitempty" {
				t.Fatalf("role JSON tag = %q, want optional role for reference resolution", got)
			}
			for _, name := range []string{"RoleRef", "RoleSelector"} {
				if _, ok := typ.FieldByName(name); !ok {
					t.Errorf("%s field not found", name)
				}
			}
		})
	}
}

func TestPostgresDatabaseStatusRoleIsOptional(t *testing.T) {
	for name, typ := range map[string]reflect.Type{
		"cluster":    reflect.TypeOf(cluster.PostgresDatabaseStatusParameters{}),
		"namespaced": reflect.TypeOf(namespaced.PostgresDatabaseStatusParameters{}),
	} {
		t.Run(name, func(t *testing.T) {
			field, ok := typ.FieldByName("Role")
			if !ok {
				t.Fatal("status role field not found")
			}
			if got := field.Tag.Get("json"); got != "role,omitempty" {
				t.Fatalf("status role JSON tag = %q, want optional role", got)
			}
		})
	}
}

func TestPostgresDatabaseReferencesConfigured(t *testing.T) {
	for name, configure := range map[string]func(*config.Provider){
		"cluster":    Configure,
		"namespaced": namespacedconfig.Configure,
	} {
		t.Run(name, func(t *testing.T) {
			p := config.NewProvider([]byte(`{"format_version":"0.2","provider_schemas":{"databricks":{"resource_schemas":{}}}}`),
				"databricks", "github.com/glalanne/provider-databricks", []byte("{}"))
			r := &config.Resource{References: config.References{}}
			p.Resources["databricks_postgres_database"] = r
			configure(p)
			p.ConfigureResources()
			if slices.Contains(r.RequiredFields(), "role") {
				t.Fatalf("role must not be globally marked required, got %v", r.RequiredFields())
			}
			for _, tc := range []struct {
				path          string
				terraformName string
			}{
				{path: "parent", terraformName: "databricks_postgres_branch"},
				{path: "spec.role", terraformName: "databricks_postgres_role"},
			} {
				ref, ok := r.References[tc.path]
				if !ok {
					t.Fatalf("reference %q not configured", tc.path)
				}
				if ref.TerraformName != tc.terraformName {
					t.Fatalf("reference %q targets %q, want %q", tc.path, ref.TerraformName, tc.terraformName)
				}
				if ref.Extractor != `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("name",true)` {
					t.Fatalf("reference %q must extract status.name, got %q", tc.path, ref.Extractor)
				}
			}
		})
	}
}
