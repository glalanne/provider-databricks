/*
Copyright 2021 Upbound Inc.
*/

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/alecthomas/kingpin/v2"
	"github.com/crossplane/upjet/v2/pkg/examples/conversion"
	"github.com/crossplane/upjet/v2/pkg/pipeline"
	"github.com/databricks/terraform-provider-databricks/xpprovider"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/glalanne/provider-databricks/config"
)

func main() {
	var (
		app      = kingpin.New("generator", "Run Upjet code generation pipelines for provider-azure").DefaultEnvars()
		repoRoot = app.Arg("repo-root", "Root directory for the provider repository").Required().String()
		//skippedResourcesCSV   = app.Flag("skipped-resources-csv", "File path where a list of skipped (not-generated) Terraform resource names will be stored as a CSV").Envar("SKIPPED_RESOURCES_CSV").String()
		generatedResourceList = app.Flag("generated-resource-list", "File path where a list of the generated resources will be stored.").Envar("GENERATED_RESOURCE_LIST").Default("../config/generated.lst").String()
	)
	kingpin.MustParse(app.Parse(os.Args[1:]))

	absRootDir, err := filepath.Abs(*repoRoot)
	if err != nil {
		panic(fmt.Sprintf("cannot calculate the absolute path with %s", *repoRoot))
	}

	ctx := context.Background()
	fwProvider, sdkProvider, err := xpprovider.GetProvider(ctx)
	kingpin.FatalIfError(err, "Cannot get the Terraform provider")

	// Pass 1: generate legacy APIs so v1alpha1 keeps the original
	// singleton-list (array) schema shape.
	pcAlpha, err := config.GetProviderV1Alpha1Legacy(context.Background(), fwProvider, sdkProvider, true)
	kingpin.FatalIfError(err, "Cannot initialize the cluster-scoped legacy v1alpha1 provider configuration")

	pnsAlpha, err := config.GetProviderNamespacedV1Alpha1Legacy(context.Background(), fwProvider, sdkProvider, true)
	kingpin.FatalIfError(err, "Cannot initialize the namespaced legacy v1alpha1 provider configuration")

	dumpGeneratedResourceList(pcAlpha, generatedResourceList)

	pipeline.Run(pcAlpha, pnsAlpha, absRootDir)

	// Pass 2: generate latest APIs with embedded-object singleton conversion.
	pc, err := config.GetProvider(context.Background(), fwProvider, sdkProvider, true)
	kingpin.FatalIfError(err, "Cannot initialize the cluster-scoped provider configuration")

	pns, err := config.GetProviderNamespaced(context.Background(), fwProvider, sdkProvider, true)
	kingpin.FatalIfError(err, "Cannot initialize the namespaced provider configuration")

	pipeline.Run(pc, pns, absRootDir)

	kingpin.FatalIfError(conversion.ApplyAPIConverters(pc, "../examples-generated/cluster", "../hack/boilerplate.yaml.txt"), "Cannot convert singleton lists to embedded objects in example cluster-scoped resource manifests.")
	kingpin.FatalIfError(conversion.ApplyAPIConverters(pns, "../examples-generated/namespaced", "../hack/boilerplate.yaml.txt"), "Cannot convert singleton lists to embedded objects in example namespace-scoped resource manifests.")
}

func dumpGeneratedResourceList(p *ujconfig.Provider, targetPath *string) {
	if len(*targetPath) == 0 {
		return
	}
	generatedResources := make([]string, 0, len(p.Resources))
	for name := range p.Resources {
		generatedResources = append(generatedResources, name)
	}
	sort.Strings(generatedResources)
	buff, err := json.MarshalIndent(generatedResources, "", "")
	if err != nil {
		panic(fmt.Sprintf("Cannot marshal native schema versions to JSON: %s", err.Error()))
	}
	if err := os.WriteFile(*targetPath, buff, 0o600); err != nil {
		panic(fmt.Sprintf("Cannot write native schema versions of generated resources to file %s: %s", *targetPath, err.Error()))
	}
}
