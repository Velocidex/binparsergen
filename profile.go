package binparsergen

import (
	"fmt"
	"strings"
)

/*
	 A profile is a factory object for all its containing types. We
	   store all the member offsets for all its structs in this object so
	   we can tweak offsets on the fly. This allows us to cater for
	   different versions. For example:

	   type RegistryProfile struct {
		Off_LARGE_INTEGER_HighPart               int64
		Off_LARGE_INTEGER_LowPart                int64
		Off_LARGE_INTEGER_QuadPart               int64
	       ....
	   }

	   The profile is initialized with the offsets defined in the current
	   profile json file but may be overridden if a more up to date file
	   is available.

	   Profiles also contain methods for all their structs. For example
	   this method will be generated to parse a HCELL struct at the
	   specified offset.

	   func (self *RegistryProfile) HCELL(reader io.ReaderAt, offset int64) *HCELL {
	     ....
	   }

	   This allows structs to be grouped into logical units all controlled
	   via the same profile (typically compilation units).
*/
func GenerateProfileCode(
	profile_name string,
	shadowed_profile_name string,
	profile map[string]*StructDefinition) string {

	is_shadowed := profile_name != shadowed_profile_name

	init := []string{}
	profile_ref := "self"
	result := fmt.Sprintf("type %[1]s struct {", shadowed_profile_name)
	if is_shadowed {
		result += fmt.Sprintf("\n   Profile *%[1]s\n", profile_name)
		init = append(init, "nil")
		profile_ref = "self.Profile"
	}

	factories := ""
	for _, struct_name := range SortedKeys(profile) {
		struct_def := profile[struct_name]
		struct_name = NormalizeName(struct_name)
		for _, field_name := range struct_def.fields {
			field_def := struct_def.Fields[field_name]
			if field_def == nil {
				continue
			}

			result += fmt.Sprintf("    Off_%s_%s int64\n",
				struct_name, field_name)
			init = append(init, fmt.Sprintf("%d", field_def.Offset))
		}
		factories += fmt.Sprintf(`
func (self *%[1]s) %[2]s(reader io.ReaderAt, offset int64) *%[2]s {
    return &%[2]s{Reader: reader, Offset: offset, Profile: %[3]s}
}

`, shadowed_profile_name, struct_name, profile_ref)
	}

	result += fmt.Sprintf(`}

func New%[1]s() *%[1]s {
    self := &%[1]s{%[2]s}
    return self
}
%s
`, shadowed_profile_name, strings.Join(init, ","), factories)

	return result
}
