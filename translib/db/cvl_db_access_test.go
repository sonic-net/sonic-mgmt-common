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

package db

import (
	"os"
	"strconv"
	"testing"

	ctypes "github.com/Azure/sonic-mgmt-common/cvl/common"
)

func TestCvlDBAccessCountTxEntries(t *testing.T) {
	d := newTestDB(t, Options{
		DBNo:                    ConfigDB,
		DisableCVLCheck:         true,
		ForceNewRedisConnection: true,
		TableNameSeparator:      "|",
		KeySeparator:            "|",
	})
	ts := TableSpec{Name: "CVL_COUNT_TX_" + strconv.Itoa(os.Getpid())}
	k1, k3 := Key{Comp: []string{"k1"}}, Key{Comp: []string{"k3"}}
	rk1, rk3 := d.key2redis(&ts, k1), d.key2redis(&ts, k3)
	setupTestData(t, d.client, map[string]map[string]interface{}{
		rk1:             {"a": "1"},
		ts.Name + "|k2": {"a": "1"},
	})

	// k1 is in redis and has a pending write; k3 is only a pending write
	if err := d.StartTx(nil, nil); err != nil {
		t.Fatalf("StartTx() failed: %v", err)
	}
	t.Cleanup(func() { d.AbortTx() })
	for _, k := range []Key{k1, k3} {
		if err := d.SetEntry(&ts, k, Value{Field: map[string]string{"a": "2"}}); err != nil {
			t.Fatalf("SetEntry(%v) failed: %v", k, err)
		}
	}

	access := &cvlDBAccess{Db: d}
	pattern := ts.Name + "|*"
	tests := []struct {
		name string
		s    ctypes.Search
		want int64
	}{
		{"all", ctypes.Search{Pattern: pattern}, 3},
		{"exclude", ctypes.Search{Pattern: pattern, ExcludeKeys: []string{rk1, rk3}}, 1},
		{"exclude_other_table", ctypes.Search{Pattern: pattern, ExcludeKeys: []string{"OTHER|k1"}}, 3},
		{"predicate", ctypes.Search{Pattern: pattern, Predicate: "h['a'] == '2'"}, 2},
		{"predicate_exclude", ctypes.Search{Pattern: pattern, Predicate: "h['a'] == '2'", ExcludeKeys: []string{rk1}}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := access.Count(tc.s).Result()
			if err != nil || got != tc.want {
				t.Fatalf("Count(%+v) = (%d, %v), want (%d, nil)", tc.s, got, err, tc.want)
			}
		})
	}
}
