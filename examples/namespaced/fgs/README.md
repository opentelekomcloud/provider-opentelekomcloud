# FGS test cases

## function.yaml

Test case: `function.yaml` - creates a FunctionGraph function with LTS logging and a
dependency package, plus a timer trigger, a test event and an async invocation config
that reference the function.

### APIs used

| Kind | Full API name |
|------|---------------|
| GroupV2 | `groupv2s.lts.opentelekomcloud.m.crossplane.io` |
| StreamV2 | `streamv2s.lts.opentelekomcloud.m.crossplane.io` |
| DependencyVersionV2 | `dependencyversionv2s.fgs.opentelekomcloud.m.crossplane.io` |
| FunctionV2 | `functionv2s.fgs.opentelekomcloud.m.crossplane.io` |
| TriggerV2 | `triggerv2s.fgs.opentelekomcloud.m.crossplane.io` |
| EventV2 | `eventv2s.fgs.opentelekomcloud.m.crossplane.io` |
| AsyncInvokeConfigV2 | `asyncinvokeconfigv2s.fgs.opentelekomcloud.m.crossplane.io` |

### References

| Resource | Field | Resolved from |
|----------|-------|---------------|
| FunctionV2 | `logGroupSelector` → `logGroupId` | GroupV2 ID |
| FunctionV2 | `logGroupNameSelector` → `logGroupName` | GroupV2 `groupName` |
| FunctionV2 | `logStreamSelector` → `logTopicId` | StreamV2 ID |
| FunctionV2 | `logStreamNameSelector` → `logTopicName` | StreamV2 `streamName` |
| FunctionV2 | `dependencySelector` → `dependList` | DependencyVersionV2 `versionId` |
| TriggerV2, EventV2, AsyncInvokeConfigV2 | `functionSelector` → `functionUrn` | FunctionV2 `urn` |

### Configuration needed

| Item | Where | What to do |
|------|-------|-----------|
| `${Rand.RFC1123Subdomain}` | names of all resources | Replace with a unique RFC1123-compatible suffix (or leave for the example generator to substitute) |
| `logGroupName` / `logTopicName` | FunctionV2 | Resolved from GroupV2 / StreamV2 via `logGroupNameSelector` / `logStreamNameSelector`; if set explicitly, must match `groupName` / `streamName` (Terraform requires them together with the IDs) |
| `link` | DependencyVersionV2 | OBS URL of the dependency ZIP - change to a package reachable in your region |
| `runtime: Python3.9` | DependencyVersionV2, FunctionV2 | Change to the runtime you need (must match between function and dependency) |
| `funcCode` | FunctionV2 | Base64-encoded inline code |
| `content` | EventV2 | Base64-encoded test event body |
| `namespace: test` | all resources | All resources are created in the `test` namespace - adjust if needed |

## function-vpc.yaml

Test case: `function-vpc.yaml` - creates a FunctionGraph function with VPC access.
Marked as manual intervention because FunctionGraph needs an existing agency with VPC
permissions.

### APIs used

| Kind | Full API name |
|------|---------------|
| VpcV1 | `vpcv1s.vpc.opentelekomcloud.m.crossplane.io` |
| SubnetV1 | `subnetv1s.vpc.opentelekomcloud.m.crossplane.io` |
| FunctionV2 | `functionv2s.fgs.opentelekomcloud.m.crossplane.io` |

### References

| Resource | Field | Resolved from |
|----------|-------|---------------|
| FunctionV2 | `vpcSelector` → `vpcId` | VpcV1 ID |
| FunctionV2 | `subnetSelector` → `networkId` | SubnetV1 network ID |
| FunctionV2 | `networkController[].triggerAccessVpcs[].vpcSelector` → `vpcId` | VpcV1 ID |
| FunctionV2 | `agencySelector` / `appAgencySelector` → `agency` / `appAgency` | AgencyV3 name (alternative to the literal value) |

### Configuration needed

| Item | Where | What to do |
|------|-------|-----------|
| `REPLACE_WITH_FGS_AGENCY_NAME` | FunctionV2 `spec.forProvider.agency` | Name of an IAM agency delegated to FunctionGraph with VPC permissions (or use `agencySelector` to reference an `AgencyV3`) |
| `${Rand.RFC1123Subdomain}` | names of all resources | Replace with a unique RFC1123-compatible suffix |
| `cidr` / `gatewayIp` | VpcV1, SubnetV1 | Adjust to your network layout |
| `namespace: test` | all resources | All resources are created in the `test` namespace - adjust if needed |

## function-alias.yaml

Test case: `function-alias.yaml` - creates a FunctionGraph function, publishes version `v1`
and points the alias `stable` at it.

### APIs used

| Kind | Full API name |
|------|---------------|
| FunctionV2 | `functionv2s.fgs.opentelekomcloud.m.crossplane.io` |
| PublishVersionV2 | `publishversionv2s.fgs.opentelekomcloud.m.crossplane.io` |
| AliasV2 | `aliasv2s.fgs.opentelekomcloud.m.crossplane.io` |

### References

| Resource | Field | Resolved from |
|----------|-------|---------------|
| PublishVersionV2, AliasV2 | `functionSelector` → `functionUrn` | FunctionV2 `urn` |
| AliasV2 | `versionSelector` → `version` | PublishVersionV2 `version` |

### Configuration needed

| Item | Where | What to do |
|------|-------|-----------|
| `crossplane.io/external-name` | AliasV2 | Alias name (letters, digits, `-`, `_`; starts with a letter). Defaults to `metadata.name` |
| `version` | PublishVersionV2 | Version name to publish |
| `namespace: test` | all resources | All resources are created in the `test` namespace - adjust if needed |

### Notes

- `PublishVersionV2` cannot be deleted through the API: deleting the managed resource only
  removes it from Crossplane, the published version stays in the cloud.
- `PublishVersionV2` and `AliasV2` are imported via `crossplane.io/external-name`:
  `<function_urn>/<version>` for a version, `<alias_name>` (plus `functionUrn` in `forProvider`) for an alias.
- `DependencyVersionV2.file` embeds the ZIP into the CR; etcd limits objects to ~1.5 MB, so use `link` for larger packages.

## Prerequisites

These examples require a configured `ClusterProviderConfig` - see [providerconfig](../providerconfig/README.md).
