package config

import (
	"context"
	"testing"
)

func TestFgsAliasExternalNameRoundTrip(t *testing.T) {
	const (
		urn   = "urn:fss:eu-de:0123456789abcdef:function:default:my-func"
		alias = "stable"
		id    = urn + "/" + alias
	)
	en := ExternalNameConfigs["opentelekomcloud_fgs_alias_v2"]

	got, err := en.GetIDFn(context.Background(), alias, map[string]any{"function_urn": urn}, nil)
	if err != nil || got != id {
		t.Fatalf("GetIDFn() = %q, %v; want %q", got, err, id)
	}

	name, err := en.GetExternalNameFn(map[string]any{"id": id})
	if err != nil || name != alias {
		t.Fatalf("GetExternalNameFn() = %q, %v; want %q", name, err, alias)
	}
}
