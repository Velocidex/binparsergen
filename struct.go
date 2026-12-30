package binparsergen

import (
	"fmt"
	"strings"
)

func GeneratePrototypes() string {
	result := ""
	for _, k := range SortedKeys(prototypes) {
		result += prototypes[k]
	}

	return result
}

func isFieldCached(spec *ConversionSpec, struct_name, field string) bool {
	if spec.CachedFields == nil {
		return false
	}

	fields, pres := spec.CachedFields[struct_name]
	if !pres {
		return false
	}

	return InString(fields, field)
}

func GenerateStructCode(
	spec *ConversionSpec,
	name string,
	profile_name string,
	definition *StructDefinition) string {

	struct_definition_extras := ""
	result := ""
	for _, field_name := range definition.fields {
		field_def := definition.Fields[field_name]
		if field_def == nil {
			continue
		}

		parser := field_def.GetParser()
		cache_compiler, ok := parser.(CacheableField)
		if ok && isFieldCached(spec, name, field_name) {
			struct_definition_extras += fmt.Sprintf(`
    _%[1]s *%[2]s
`, field_name, field_def.GetParser().GoType())

			result += cache_compiler.CompileCached(name, field_name)
		} else {
			result += parser.Compile(name, field_name)
		}

	}

	// If there are any cached fields we need a mutex to protect them.
	if struct_definition_extras != "" {
		struct_definition_extras = "\n\n    mu sync.Mutex" +
			struct_definition_extras
	}

	header := fmt.Sprintf(`
type %[1]s struct {
    Reader io.ReaderAt
    Offset int64
    Profile *%[2]s %[3]s
}

func (self *%[1]s) Size() int {
    return %[4]d
}
`,
		name, profile_name,
		struct_definition_extras, definition.Size)

	return header + result
}

func GenerateDebugString(name string, profile_name string, definition *StructDefinition) string {
	result := fmt.Sprintf(
		"func (self *%s) DebugString() string {\n    result := fmt.Sprintf("+
			"\"struct %s @ %%#x:\\n\", self.Offset)\n", name, name)
	for _, field_name := range definition.fields {
		field_def := definition.Fields[field_name]
		if field_def == nil {
			continue
		}

		if field_def.StringParser != nil ||
			field_def.UTF16StringParser != nil {
			result += fmt.Sprintf(
				"    result += fmt.Sprintf(\"  %[1]s: %%v\\n\", string(self.%[1]s()))\n",
				field_name)

		} else if field_def.Uint64Parser != nil ||
			field_def.Int64Parser != nil ||
			field_def.BitField != nil ||
			field_def.Uint16Parser != nil ||
			field_def.Int16Parser != nil ||
			field_def.Uint32Parser != nil ||
			field_def.Int32Parser != nil ||
			field_def.Uint8Parser != nil ||
			field_def.Int8Parser != nil {
			result += fmt.Sprintf(
				"    result += fmt.Sprintf(\"  %[1]s: %%#0x\\n\", self.%[1]s())\n",
				field_name)
		} else if field_def.Enumeration != nil || field_def.Flags != nil {
			result += fmt.Sprintf(
				"    result += fmt.Sprintf(\"  %[1]s: %%v\\n\", self.%[1]s().DebugString())\n",
				field_name)

		} else if field_def.StructParser != nil {
			result += fmt.Sprintf(
				"    result += fmt.Sprintf(\"  %[1]s: {\\n%%v}\\n\", indent(self.%[1]s().DebugString()))\n",
				field_name)
		}
	}

	result += "    return result\n}\n"

	return result
}

// Convert names to something which is exportable by Go.
func NormalizeName(name string) string {
	name = strings.TrimLeft(name, "_")
	return strings.ToUpper(name[:1]) + name[1:]
}
