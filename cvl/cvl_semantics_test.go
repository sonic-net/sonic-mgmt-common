package cvl

import (
	"testing"

	"github.com/antchfx/xmlquery"
)

func TestYangNodeValue_EmptyLeaf(t *testing.T) {
	if got := yangNodeValue(nil); got != "" {
		t.Errorf("nil node: got %q, want empty", got)
	}
	empty := &xmlquery.Node{Type: xmlquery.ElementNode, Data: "description"}
	if got := yangNodeValue(empty); got != "" {
		t.Errorf("empty leaf: got %q, want empty", got)
	}
	withText := &xmlquery.Node{Type: xmlquery.ElementNode, Data: "description"}
	withText.FirstChild = &xmlquery.Node{Type: xmlquery.TextNode, Data: "mgmt"}
	if got := yangNodeValue(withText); got != "mgmt" {
		t.Errorf("text child: got %q, want mgmt", got)
	}
	list := &xmlquery.Node{Type: xmlquery.ElementNode, Data: "VLAN_LIST"}
	list.FirstChild = &xmlquery.Node{Type: xmlquery.ElementNode, Data: "name"}
	if got := yangNodeValue(list); got != "" {
		t.Errorf("element child: got %q, want empty", got)
	}
}
