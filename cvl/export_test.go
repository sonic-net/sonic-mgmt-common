package cvl

// Test-only exports for package cvl_test (see Go's export_test.go convention).

func FilterFullRowDeletes(jsonMap *map[string]interface{}) *map[string]interface{} {
	return filterFullRowDeletes(jsonMap)
}
