package cvl

import (
	"testing"

	cmn "github.com/Azure/sonic-mgmt-common/cvl/common"
)

type depDeleteStrSliceResult []string

func (r depDeleteStrSliceResult) Result() ([]string, error) {
	return r, nil
}

type depDeletePipe struct {
	keyCalls *int
}

func (p *depDeletePipe) Keys(pattern string) cmn.StrSliceResult {
	*p.keyCalls++
	switch pattern {
	case "A|1":
		return depDeleteStrSliceResult{"A|1"}
	case "B|1":
		return depDeleteStrSliceResult{"B|1"}
	default:
		return depDeleteStrSliceResult{}
	}
}

func (*depDeletePipe) HGet(string, string) cmn.StrResult {
	return nil
}

func (*depDeletePipe) HMGet(string, ...string) cmn.SliceResult {
	return nil
}

func (*depDeletePipe) HGetAll(string) cmn.StrMapResult {
	return nil
}

func (*depDeletePipe) Exec() error {
	return nil
}

func (*depDeletePipe) Close() {}

type depDeleteDB struct {
	keyCalls int
}

func (*depDeleteDB) Exists(string) cmn.IntResult {
	return nil
}

func (*depDeleteDB) Keys(string) cmn.StrSliceResult {
	return nil
}

func (*depDeleteDB) HGet(string, string) cmn.StrResult {
	return nil
}

func (*depDeleteDB) HMGet(string, ...string) cmn.SliceResult {
	return nil
}

func (*depDeleteDB) HGetAll(string) cmn.StrMapResult {
	return nil
}

func (db *depDeleteDB) Pipeline() cmn.PipeResult {
	return &depDeletePipe{keyCalls: &db.keyCalls}
}

func (*depDeleteDB) Lookup(cmn.Search) cmn.JsonResult {
	return nil
}

func (*depDeleteDB) Count(cmn.Search) cmn.IntResult {
	return nil
}

func TestGetDepDataForDelete_EmptyRedisKey(t *testing.T) {
	visited := map[string]struct{}{}

	got := (&CVL{}).getDepDataForDelete("", visited)
	if len(got) != 0 {
		t.Fatalf("empty redisKey should not be expanded, got %d entries", len(got))
	}
	if _, occupied := visited[""]; occupied {
		t.Fatal("empty redisKey must not occupy visited[\"\"]")
	}
}

func TestGetDepDataForDelete_VisitedShortCircuit(t *testing.T) {
	c := &CVL{}
	visited := map[string]struct{}{"PORT|Ethernet7": {}}

	got := c.getDepDataForDelete("PORT|Ethernet7", visited)
	if len(got) != 0 {
		t.Fatalf("already-visited key should not be expanded, got %d entries", len(got))
	}
}

// Mutates package-level modelInfo.tableInfo without a lock (same pattern as
// other CVL tests). Keep serial; do not run with t.Parallel().
func TestGetDepDeleteField_VisitedMandatoryDependency(t *testing.T) {
	const (
		table = "TEST_DEP_DELETE"
		key   = "entry"
		field = "parent"
	)

	if modelInfo.tableInfo == nil {
		modelInfo.tableInfo = make(map[string]*modelTableInfo)
	}
	previous, existed := modelInfo.tableInfo[table]
	modelInfo.tableInfo[table] = &modelTableInfo{
		redisKeyDelim: "|",
		mandatoryNodes: map[string]bool{
			field: true,
		},
	}
	t.Cleanup(func() {
		if existed {
			modelInfo.tableInfo[table] = previous
		} else {
			delete(modelInfo.tableInfo, table)
		}
	})

	redisKey := table + "|" + key
	visited := map[string]struct{}{redisKey: {}}
	jsonData := `{"TEST_DEP_DELETE":{"entry":{"parent":"value"}}}`

	got := (&CVL{}).getDepDeleteField("ROOT|entry", field, "value", jsonData, visited)
	if len(got) != 1 {
		t.Fatalf("expected one dependent entry, got %d", len(got))
	}
	if _, exists := got[0].Entry[redisKey]; !exists {
		t.Fatalf("expected dependent entry %q, got %v", redisKey, got[0].Entry)
	}
}

// Mutates package-level modelInfo.tableInfo without a lock (same pattern as
// other CVL tests). Keep serial; do not run with t.Parallel().
func TestGetDepDataForDelete_CyclicDependencyTerminates(t *testing.T) {
	const (
		tableA = "A"
		tableB = "B"
	)

	if modelInfo.tableInfo == nil {
		modelInfo.tableInfo = make(map[string]*modelTableInfo)
	}
	oldA, hadA := modelInfo.tableInfo[tableA]
	oldB, hadB := modelInfo.tableInfo[tableB]
	modelInfo.tableInfo[tableA] = &modelTableInfo{
		keys:            []string{"b"},
		redisKeyDelim:   "|",
		redisKeyPattern: "A|{b}",
		leafRef: map[string][]*leafRefInfo{
			"b": {{
				path:           "../B",
				yangListNames:  []string{tableB},
				targetNodeName: "id",
			}},
		},
		refFromTables: []tblFieldPair{{tableName: tableB, field: "a"}},
	}
	modelInfo.tableInfo[tableB] = &modelTableInfo{
		keys:            []string{"a"},
		redisKeyDelim:   "|",
		redisKeyPattern: "B|{a}",
		leafRef: map[string][]*leafRefInfo{
			"a": {{
				path:           "../A",
				yangListNames:  []string{tableA},
				targetNodeName: "id",
			}},
		},
		refFromTables: []tblFieldPair{{tableName: tableA, field: "b"}},
	}
	t.Cleanup(func() {
		if hadA {
			modelInfo.tableInfo[tableA] = oldA
		} else {
			delete(modelInfo.tableInfo, tableA)
		}
		if hadB {
			modelInfo.tableInfo[tableB] = oldB
		} else {
			delete(modelInfo.tableInfo, tableB)
		}
	})

	db := &depDeleteDB{}
	got := (&CVL{dbAccess: db}).GetDepDataForDelete("A|1")

	if db.keyCalls != 2 {
		t.Fatalf("expected each side of the cycle to expand once, got %d expansions", db.keyCalls)
	}
	if len(got) != 2 {
		t.Fatalf("expected two dependent entries, got %d: %v", len(got), got)
	}
	if _, exists := got[0].Entry["B|1"]; !exists {
		t.Fatalf("expected B|1 as the first dependency, got %v", got[0].Entry)
	}
	//A|1 as the second dependent is expected: B's reverse leafref rediscovers
	//A after A was already marked visited, so recursion stops but the
	//dependent entry from B's key walk is still recorded.
	if _, exists := got[1].Entry["A|1"]; !exists {
		t.Fatalf("expected A|1 as the second dependency, got %v", got[1].Entry)
	}
}
