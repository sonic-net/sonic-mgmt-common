package cvl

// Test-only exports for package cvl_test (see Go's export_test.go convention).

func GetYangListToRedisTbl(yangListName string) string {
	return getYangListToRedisTbl(yangListName)
}

// SetupTestTableInfo installs redisTableName entries and returns a restore func.
func SetupTestTableInfo(entries map[string]string) func() {
	if modelInfo.tableInfo == nil {
		modelInfo.tableInfo = make(map[string]*modelTableInfo)
	}
	prev := make(map[string]*modelTableInfo, len(entries))
	had := make(map[string]bool, len(entries))
	for name, redisName := range entries {
		p, ok := modelInfo.tableInfo[name]
		prev[name], had[name] = p, ok
		modelInfo.tableInfo[name] = &modelTableInfo{
			redisTableName: redisName,
			redisKeyDelim:  "|",
		}
	}
	return func() {
		for name := range entries {
			if had[name] {
				modelInfo.tableInfo[name] = prev[name]
			} else {
				delete(modelInfo.tableInfo, name)
			}
		}
	}
}
