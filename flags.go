package binparsergen

import (
	"fmt"
	"sort"
)

type Flags struct {
	BaseParser
	Maskmap map[string]int `json:"maskmap,omitempty"`
	Bitmap  map[string]int `json:"bitmap,omitempty"`
	Target  string         `json:"target,omitempty"`
}

func (self *Flags) Prototype() string {
	return `
type Flags struct {
    Value uint64
    Names  map[string]bool
}

func (self Flags) DebugString() string {
    names := []string{}
    for k := range self.Names {
      names = append(names, k)
    }

    sort.Strings(names)

    return fmt.Sprintf("%d (%s)", self.Value, strings.Join(names, ","))
}

func (self Flags) IsSet(flag string) bool {
    result, _ := self.Names[flag]
    return result
}

func (self Flags) Values() []string {
    result := make([]string, 0, len(self.Names))
    for k := range self.Names {
       result = append(result, k)
    }
    return result
}

`
}

func (self Flags) PrototypeName() string {
	return "Flags"
}

func (self Flags) Compile(struct_name string, field_name string) string {
	parser_func := "ParseUint64"
	switch self.Target {
	case "unsigned long":
		parser_func = "ParseUint32"
	case "unsigned short":
		parser_func = "ParseUint16"
	case "unsigned char":
		parser_func = "ParseUint8"
	}
	result := fmt.Sprintf(`
func (self *%[1]s) %[2]s() *Flags {
   value := %[3]s(self.Reader, self.Profile.Off_%[1]s_%[2]s + self.Offset)
   names := make(map[string]bool)

`, struct_name, field_name, parser_func)

	// Order by mask
	type _mask struct {
		mask int
		key  string
	}

	if len(self.Maskmap) > 0 {
		var masks []_mask
		for k, mask := range self.Maskmap {
			masks = append(masks, _mask{
				mask: mask,
				key:  k,
			})
		}
		sort.Slice(masks, func(i, j int) bool {
			return masks[i].mask < masks[j].mask
		})

		for _, m := range masks {
			result += fmt.Sprintf(`
   if value & %[1]v != 0 {
      names["%[2]s"] = true
   }
`, m.mask, m.key)
		}
	}

	if len(self.Bitmap) > 0 {
		var bitmaps []_mask
		for k, mask := range self.Bitmap {
			bitmaps = append(bitmaps, _mask{
				mask: mask,
				key:  k,
			})
		}
		sort.Slice(bitmaps, func(i, j int) bool {
			return bitmaps[i].mask < bitmaps[j].mask
		})

		for _, m := range bitmaps {
			result += fmt.Sprintf(`
   if value & (1 << %[2]v) != 0 {
      names["%[1]s"] = true
   }
`, m.key, m.mask)
		}
	}

	result += `
   return &Flags{Value: uint64(value), Names: names}
}

`
	return result
}

func (self Flags) GoType() string {
	return "uint64"
}

func (self Flags) Size(value string) string {
	return "8"
}
