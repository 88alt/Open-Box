package subs

import (
	"reflect"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

func TestGroupNodesByRegion(t *testing.T) {
	nodes := []sub.Node{{Tag: "破晓 | 香港-01"}, {Tag: "美国-01"}, {Tag: "其他-01"}, {Tag: "备用 | 香港-02"}}
	got := groupNodesByRegion(nodes, "")
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	if got[0]["name"] != "香港" || got[2]["name"] != "其他地区" {
		t.Fatalf("%+v", got)
	}
	if !reflect.DeepEqual(got[0]["nodeTags"], []string{"破晓 | 香港-01", "备用 | 香港-02"}) {
		t.Fatalf("%+v", got[0])
	}
	if got[0]["type"] != "urltest" {
		t.Fatalf("%+v", got[0])
	}
}
