package fg

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/opentelekomcloud/provider-opentelekomcloud/config/common"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("opentelekomcloud_fgs_function_v2", func(r *config.Resource) {
		// Optional+Computed fields with RequiredWith constraints; see namespaced/fg.
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"log_group_id", "log_topic_id", "log_group_name", "log_topic_name", "dns_list"},
		}
	})
	p.AddResourceConfigurator("opentelekomcloud_fgs_publish_version_v2", common.FixPublishVersionExample)
}
