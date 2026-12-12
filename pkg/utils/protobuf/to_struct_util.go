package protobuf

import "google.golang.org/protobuf/types/known/structpb"

// ToStruct any → Struct
func ToStruct(m map[string]any) *structpb.Struct {
	if m == nil {
		return nil
	}

	s, _ := structpb.NewStruct(m)

	return s
}

// FromStruct Struct → any
func FromStruct(s *structpb.Struct) map[string]any {
	if s == nil {
		return nil
	}

	return s.AsMap()
}

// ToStructs []any → []Struct
func ToStructs(ms []map[string]any) []*structpb.Struct {
	if ms == nil {
		return nil
	}

	ss := make([]*structpb.Struct, len(ms))
	for i, m := range ms {
		ss[i] = ToStruct(m)
	}

	return ss
}

// FromStructs []Struct → []any
func FromStructs(ss []*structpb.Struct) []map[string]any {
	if ss == nil {
		return nil
	}

	ms := make([]map[string]any, len(ss))
	for i, s := range ss {
		ms[i] = FromStruct(s)
	}

	return ms
}
