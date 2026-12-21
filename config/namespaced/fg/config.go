package fg

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/opentelekomcloud/provider-opentelekomcloud/config/common"
)

const (
	tfFgsAliasV2             = "opentelekomcloud_fgs_alias_v2"
	tfFgsAsyncInvokeConfigV2 = "opentelekomcloud_fgs_async_invoke_config_v2"
	tfFgsDependencyVersionV2 = "opentelekomcloud_fgs_dependency_version_v2"
	tfFgsEventV2             = "opentelekomcloud_fgs_event_v2"
	tfFgsFunctionV2          = "opentelekomcloud_fgs_function_v2"
	tfFgsPublishVersionV2    = "opentelekomcloud_fgs_publish_version_v2"
	tfFgsTriggerV2           = "opentelekomcloud_fgs_trigger_v2"
	tfIdentityAgencyV3       = "opentelekomcloud_identity_agency_v3"
	tfLtsGroupV2             = "opentelekomcloud_lts_group_v2"
	tfLtsStreamV2            = "opentelekomcloud_lts_stream_v2"
	tfVpcSubnetV1            = "opentelekomcloud_vpc_subnet_v1"
	tfVpcV1                  = "opentelekomcloud_vpc_v1"

	selectorFieldNameAgency        = "AgencySelector"
	refFieldNameAgency             = "AgencyRef"
	selectorFieldNameAppAgency     = "AppAgencySelector"
	refFieldNameAppAgency          = "AppAgencyRef"
	selectorFieldNameDependency    = "DependencySelector"
	refFieldNameDependency         = "DependencyRefs"
	selectorFieldNameFunction      = "FunctionSelector"
	refFieldNameFunction           = "FunctionRef"
	selectorFieldNameLogGroup      = "LogGroupSelector"
	refFieldNameLogGroup           = "LogGroupRef"
	selectorFieldNameLogGroupName  = "LogGroupNameSelector"
	refFieldNameLogGroupName       = "LogGroupNameRef"
	selectorFieldNameLogStream     = "LogStreamSelector"
	refFieldNameLogStream          = "LogStreamRef"
	selectorFieldNameLogStreamName = "LogStreamNameSelector"
	refFieldNameLogStreamName      = "LogStreamNameRef"
	selectorFieldNameSubnet        = "SubnetSelector"
	refFieldNameSubnet             = "SubnetRef"
	selectorFieldNameVersion       = "VersionSelector"
	refFieldNameVersion            = "VersionRef"
	selectorFieldNameVPC           = "VPCSelector"
	refFieldNameVPC                = "VPCRef"
)

// functionLateInitIgnoredFields are Optional+Computed fields with RequiredWith
// constraints; late-initializing one of them without its peers breaks validation
// (e.g. Read never sets log_group_name/log_topic_name).
var functionLateInitIgnoredFields = []string{"log_group_id", "log_topic_id", "log_group_name", "log_topic_name", "dns_list"}

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator(tfFgsFunctionV2, configureFunction)
	p.AddResourceConfigurator(tfFgsAliasV2, configureAlias)
	p.AddResourceConfigurator(tfFgsPublishVersionV2, common.FixPublishVersionExample)
	p.AddResourceConfigurator(tfFgsTriggerV2, configureTrigger)

	for _, name := range []string{tfFgsAliasV2, tfFgsAsyncInvokeConfigV2, tfFgsEventV2, tfFgsPublishVersionV2, tfFgsTriggerV2} {
		p.AddResourceConfigurator(name, configureFunctionURNReference)
	}
}

func configureAlias(r *config.Resource) {
	r.References["version"] = config.Reference{
		TerraformName:     tfFgsPublishVersionV2,
		Extractor:         common.FunctionVersionExtractor,
		SelectorFieldName: selectorFieldNameVersion,
		RefFieldName:      refFieldNameVersion,
	}
}

// configureTrigger normalizes event_data: TF Read returns it compact with sorted
// keys, any other formatting causes a permanent diff and the update is rejected
// for TIMER triggers (FSS.1153).
func configureTrigger(r *config.Resource) {
	r.TerraformConversions = append(r.TerraformConversions, common.JSONNormalizer{Fields: []string{"event_data"}})
}

func configureFunction(r *config.Resource) {
	r.LateInitializer = config.LateInitializer{
		IgnoredFields: functionLateInitIgnoredFields,
	}
	vpc := config.Reference{
		TerraformName:     tfVpcV1,
		SelectorFieldName: selectorFieldNameVPC,
		RefFieldName:      refFieldNameVPC,
	}
	r.References["vpc_id"] = vpc
	r.References["network_controller.trigger_access_vpcs.vpc_id"] = vpc
	r.References["network_id"] = config.Reference{
		TerraformName:     tfVpcSubnetV1,
		Extractor:         common.NetworkIDExtractor,
		SelectorFieldName: selectorFieldNameSubnet,
		RefFieldName:      refFieldNameSubnet,
	}
	r.References["log_group_id"] = config.Reference{
		TerraformName:     tfLtsGroupV2,
		SelectorFieldName: selectorFieldNameLogGroup,
		RefFieldName:      refFieldNameLogGroup,
	}
	r.References["log_topic_id"] = config.Reference{
		TerraformName:     tfLtsStreamV2,
		SelectorFieldName: selectorFieldNameLogStream,
		RefFieldName:      refFieldNameLogStream,
	}
	r.References["log_group_name"] = config.Reference{
		TerraformName:     tfLtsGroupV2,
		Extractor:         common.LtsGroupNameExtractor,
		SelectorFieldName: selectorFieldNameLogGroupName,
		RefFieldName:      refFieldNameLogGroupName,
	}
	r.References["log_topic_name"] = config.Reference{
		TerraformName:     tfLtsStreamV2,
		Extractor:         common.LtsStreamNameExtractor,
		SelectorFieldName: selectorFieldNameLogStreamName,
		RefFieldName:      refFieldNameLogStreamName,
	}
	r.References["agency"] = config.Reference{
		TerraformName:     tfIdentityAgencyV3,
		Extractor:         common.AgencyNameExtractor,
		SelectorFieldName: selectorFieldNameAgency,
		RefFieldName:      refFieldNameAgency,
	}
	r.References["app_agency"] = config.Reference{
		TerraformName:     tfIdentityAgencyV3,
		Extractor:         common.AgencyNameExtractor,
		SelectorFieldName: selectorFieldNameAppAgency,
		RefFieldName:      refFieldNameAppAgency,
	}
	r.References["depend_list"] = config.Reference{
		TerraformName:     tfFgsDependencyVersionV2,
		Extractor:         common.DependencyVersionIDExtractor,
		SelectorFieldName: selectorFieldNameDependency,
		RefFieldName:      refFieldNameDependency,
	}
}

func configureFunctionURNReference(r *config.Resource) {
	r.References["function_urn"] = config.Reference{
		TerraformName:     tfFgsFunctionV2,
		Extractor:         common.FunctionURNExtractor,
		SelectorFieldName: selectorFieldNameFunction,
		RefFieldName:      refFieldNameFunction,
	}
}
