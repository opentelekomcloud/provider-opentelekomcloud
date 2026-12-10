package common

import (
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/registry"
)

func TestFixPublishVersionExample(t *testing.T) {
	r := &config.Resource{MetaResource: &registry.Resource{
		Examples: []registry.ResourceExample{{
			Paved: *fieldpath.Pave(map[string]any{
				"description":  "test version",
				"function_urn": "${var.function_urn}",
			}),
		}},
	}}

	FixPublishVersionExample(r)

	p := r.MetaResource.Examples[0].Paved
	if _, err := p.GetValue("description"); err == nil {
		t.Error("description must be removed")
	}
	if v, err := p.GetString("version"); err != nil || v == "" {
		t.Errorf("version = %q, %v; want non-empty", v, err)
	}
	if _, err := p.GetString("function_urn"); err != nil {
		t.Errorf("function_urn must be kept: %v", err)
	}
}

func TestFixPublishVersionExampleNoExamples(t *testing.T) {
	FixPublishVersionExample(&config.Resource{})
	FixPublishVersionExample(&config.Resource{MetaResource: &registry.Resource{}})
}
