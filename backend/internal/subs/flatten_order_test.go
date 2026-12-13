package subs

import (
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

func TestFlattenNodesKeepsOrphanOrder(t *testing.T) {
	nodes := map[string][]sub.Node{
		"a": {{Tag: "A"}},
		"z": {{Tag: "Z"}},
		"b": {{Tag: "B"}},
	}
	out := flattenNodes(nil, nodes, []string{"z", "b", "a"})
	if len(out) != 3 || out[0].Tag != "Z" || out[1].Tag != "B" || out[2].Tag != "A" {
		t.Fatalf("%+v", out)
	}
}
