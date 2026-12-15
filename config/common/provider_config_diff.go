package common

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// DropComputedProviderConfigDiff removes the computed provider_config diff
// shown for existing account-level databricks_group and databricks_group_member
// resources. The provider skips populating provider_config in state for these
// resources at account level, causing a spurious in-place diff. Replacement
// changes are preserved.
//
// Exit: remove once the embedded terraform-provider-databricks includes
// databricks/terraform-provider-databricks#6273 (fixes #6169), which clears this
// diff in CustomizeDiffDualResources.
func DropComputedProviderConfigDiff(
	diff *terraform.InstanceDiff,
	state *terraform.InstanceState,
	_ *terraform.ResourceConfig,
) (*terraform.InstanceDiff, error) {
	if diff == nil || diff.Destroy || state == nil || state.ID == "" {
		return diff, nil
	}
	for k, d := range diff.Attributes {
		if (k == "provider_config.#" || strings.HasPrefix(k, "provider_config.")) && (d == nil || !d.RequiresNew) {
			delete(diff.Attributes, k)
		}
	}
	return diff, nil
}
