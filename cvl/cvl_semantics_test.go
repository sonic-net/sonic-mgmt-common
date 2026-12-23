//////////////////////////////////////////////////////////////////////////
//
// Copyright (c) 2026 Cisco Systems, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
//////////////////////////////////////////////////////////////////////////

package cvl

import (
	"testing"

	cmn "github.com/Azure/sonic-mgmt-common/cvl/common"
)

type dependentLookupResult string

func (r dependentLookupResult) Result() (string, error) {
	return string(r), nil
}

type dependentLookupDB struct {
	cmn.DBAccess
}

func (dependentLookupDB) Lookup(cmn.Search) cmn.JsonResult {
	return dependentLookupResult(`{"EVPN_ETHERNET_SEGMENT":{"es1":{"ifname":"Ethernet0","delay-time":"20"}}}`)
}

func TestDependentLookupUsesRequestLeafValue(t *testing.T) {
	const table = "EVPN_ETHERNET_SEGMENT"
	const key = "es1"

	tests := []struct {
		name  string
		value string
	}{
		{name: "deleted"},
		{name: "updated", value: "Ethernet4"},
		{name: "unchanged", value: "Ethernet0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, ret := ValidationSessOpen(dependentLookupDB{})
			if ret != CVL_SUCCESS {
				t.Fatalf("ValidationSessOpen() = %v", ret)
			}
			t.Cleanup(func() { ValidationSessClose(c) })

			fields := map[string]interface{}{"delay-time": "20"}
			if tt.value != "" {
				fields["ifname"] = tt.value
			}
			entry := &cmn.RequestCacheType{}
			c.requestCache[table] = map[string][]*cmn.RequestCacheType{key: {entry}}
			data := map[string]interface{}{table: map[string]interface{}{key: fields}}
			if _, err := c.translateToYang(&data, false); err.ErrCode != CVL_SUCCESS {
				t.Fatalf("translateToYang() failed: %+v", err)
			}
			if !c.isInYangTree(entry.YangData) {
				t.Fatal("Request row missing from the YANG tree")
			}

			// The cached DB rows are identical on the second lookup.
			for i := 0; i < 2; i++ {
				if got := depDataCb(c, nil, table+"|"+key, "name", "", "ifname", ""); got != tt.value {
					t.Errorf("lookup %d returned %q, want %q", i+1, got, tt.value)
				}
			}
		})
	}
}
