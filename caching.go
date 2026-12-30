package binparsergen

type CacheableField interface {
	// Compile the accessor method with caching enabled. Not all types
	// support this.
	CompileCached(struct_name string, field_name string) string
}
