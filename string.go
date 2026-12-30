package binparsergen

import "fmt"

type StringParser struct {
	BaseParser
	Length uint64 `json:"length,omitempty"`
}

func (self StringParser) Prototype() string {
	return `
func ParseTerminatedString(reader io.ReaderAt, offset int64) string {
   var buf [1024]byte
   data := buf[:]
   n, err := reader.ReadAt(data, offset)
   if err != nil && err != io.EOF {
     return ""
   }
   idx := bytes.Index(data[:n], []byte{0})
   if idx < 0 {
      idx = n
   }
   return string(data[0:idx])
}

func ParseString(reader io.ReaderAt, offset int64, length int64) string {
    if length <= 0 {
       return ""
    }
    if length > int64(MAX_STRING_SIZE) {
       length = int64(MAX_STRING_SIZE)
    }

   data := make([]byte, length)
   n, err := reader.ReadAt(data, offset)
   if err != nil && err != io.EOF {
      return ""
   }
   return string(data[:n])
}

`
}

func (self StringParser) PrototypeName() string {
	return "String"
}

func (self *StringParser) Compile(struct_name string, field_name string) string {
	if self.Length == 0 {
		return fmt.Sprintf(`

func (self *%[1]s) %[2]s() string {
  return ParseTerminatedString(self.Reader, self.Profile.Off_%[1]s_%[2]s + self.Offset)
}
`, struct_name, field_name)
	}

	return fmt.Sprintf(`

func (self *%[1]s) %[2]s() string {
  return ParseString(self.Reader, self.Profile.Off_%[1]s_%[2]s + self.Offset, %[3]v)
}
`, struct_name, field_name, self.Length)
}

func (self StringParser) GoType() string {
	return "string"
}

func (self StringParser) Size(value string) string {
	return "0"
}

type UTF16StringParser struct {
	BaseParser
	Length uint64 `json:"length,omitempty"`
}

func (self UTF16StringParser) Prototype() string {
	return `
func ParseTerminatedUTF16String(reader io.ReaderAt, offset int64) string {
   var buf [1024]byte
   data := buf[:]
   n, err := reader.ReadAt(data, offset)
   if err != nil && err != io.EOF {
     return ""
   }


   // Align to 2-byte UTF-16 code units, dropping any trailing odd byte
   n &^= 1

   end := n
   for i := 0; i < n; i += 2 {
		if buf[i] == 0 && buf[i+1] == 0 {
			end = i
			break
		}
   }
   return UTF16BytesToUTF8(buf[:end], binary.LittleEndian)
}

func ParseUTF16String(reader io.ReaderAt, offset int64, length int64) string {
    if length <= 0 {
       return ""
    }
    if length > int64(MAX_STRING_SIZE) {
       length = int64(MAX_STRING_SIZE)
    }

   data := make([]byte, length)
   n, err := reader.ReadAt(data, offset)
   if err != nil && err != io.EOF {
     return ""
   }
   return UTF16BytesToUTF8(data[:n], binary.LittleEndian)
}

func UTF16BytesToUTF8(b []byte, o binary.ByteOrder) string {
    if len(b) == 0 {
		return ""
	}

	if len(b) >= 2 {
		if b[0] == 0xff && b[1] == 0xfe {
			o = binary.LittleEndian
			b = b[2:]
		} else if b[0] == 0xfe && b[1] == 0xff {
			o = binary.BigEndian
			b = b[2:]
		}
	}

	var out strings.Builder
	out.Grow(len(b) / 2)

	for len(b) >= 2 {
		u1 := o.Uint16(b)
		b = b[2:]

		if utf16.IsSurrogate(rune(u1)) {
			if len(b) >= 2 {
				u2 := o.Uint16(b)
				if r := utf16.DecodeRune(rune(u1), rune(u2)); r != utf8.RuneError {
					out.WriteRune(r)
					b = b[2:]
					continue
				}
			}
			out.WriteRune(utf8.RuneError)
			continue
		}

		out.WriteRune(rune(u1))
	}

	if len(b) == 1 {
		out.WriteRune(utf8.RuneError)
	}

	return out.String()
}

`
}

func (self UTF16StringParser) PrototypeName() string {
	return "UTF16String"
}

func (self *UTF16StringParser) Compile(struct_name string, field_name string) string {
	if self.Length == 0 {
		return fmt.Sprintf(`

func (self *%[1]s) %[2]s() string {
  return ParseTerminatedUTF16String(self.Reader, self.Profile.Off_%[1]s_%[2]s + self.Offset)
}
`, struct_name, field_name)
	}

	return fmt.Sprintf(`

func (self *%[1]s) %[2]s() string {
  return ParseUTF16String(self.Reader, self.Profile.Off_%[1]s_%[2]s + self.Offset, %[3]v)
}
`, struct_name, field_name, self.Length)
}

func (self UTF16StringParser) GoType() string {
	return "string"
}

func (self UTF16StringParser) Size(value string) string {
	return "0"
}
