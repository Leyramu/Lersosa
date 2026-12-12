package convertor

import (
	"reflect"
	"testing"
)

func TestMatchFieldsOverrideAndFallback(t *testing.T) {
	src := StructInfo{Fields: []Field{{Name: "ID", Type: "int64"}}}
	dst := StructInfo{FieldMap: map[string]Field{
		"ID":        {Name: "ID", Type: "int64"},
		"PackageID": {Name: "PackageID", Type: "int64"},
	}}
	policy := matchTestPolicy(nil)
	for _, tc := range []struct {
		name      string
		overrides map[string]string
		want      string
	}{
		{name: "valid override wins", overrides: map[string]string{"ID": "PackageID"}, want: "PackageID"},
		{name: "invalid override falls back", overrides: map[string]string{"ID": "Missing"}, want: "ID"},
		{name: "exact name", want: "ID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := MatchFields(src, dst, tc.overrides, policy)
			want := []Mapping{{SrcField: "ID", DstField: tc.want, Conversion: "src.ID"}}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %#v, want %#v", got, want)
			}
		})
	}
}

func TestMatchFieldsUsesPolicyAndRejectsIncompatible(t *testing.T) {
	src := StructInfo{Fields: []Field{{Name: "Status", Type: "string"}}}
	dstField := Field{Name: "ReviewStatus", Type: "string"}
	dst := StructInfo{Fields: []Field{dstField}}
	policy := matchTestPolicy(&dstField)
	got := MatchFields(src, dst, nil, policy)
	want := []Mapping{{SrcField: "Status", DstField: "ReviewStatus", Conversion: "src.Status"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("policy mapping = %#v", got)
	}
	dstField.Type = "int64"
	policy = matchTestPolicy(&dstField)
	if got := MatchFields(src, dst, nil, policy); len(got) != 0 {
		t.Fatalf("incompatible mapping = %#v", got)
	}
}

func TestMatchFieldsDeduplicatesDestination(t *testing.T) {
	src := StructInfo{Fields: []Field{{Name: "ID", Type: "int64"}, {Name: "PackageID", Type: "int64"}}}
	dst := StructInfo{FieldMap: map[string]Field{"PackageID": {Name: "PackageID", Type: "int64"}}}
	got := MatchFields(src, dst, map[string]string{"ID": "PackageID"}, matchTestPolicy(nil))
	want := []Mapping{{SrcField: "ID", DstField: "PackageID", Conversion: "src.ID"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("deduplicated mapping = %#v", got)
	}
}

func TestMatchFieldsMissingPolicyReturnsNoMappings(t *testing.T) {
	src := StructInfo{Fields: []Field{{Name: "ID", Type: "int64"}}}
	dst := StructInfo{FieldMap: map[string]Field{"ID": {Name: "ID", Type: "int64"}}}
	for _, policy := range []MatchPolicy{
		{},
		{Compatible: func(_, _ string) bool { return true }},
		{FindField: func(Field, StructInfo) *Field { return nil }, Compatible: func(_, _ string) bool { return true }},
	} {
		if got := MatchFields(src, dst, nil, policy); len(got) != 0 {
			t.Fatalf("incomplete policy mapped fields: %#v", got)
		}
	}
}

func matchTestPolicy(found *Field) MatchPolicy {
	return MatchPolicy{
		FindField:  func(Field, StructInfo) *Field { return found },
		Compatible: func(srcType, dstType string) bool { return srcType == dstType },
		Convert:    func(srcField, _ Field, srcVar string) string { return srcVar + "." + srcField.Name },
	}
}

func TestAppendMissingMappingsPreservesExistingDestinations(t *testing.T) {
	base := []Mapping{{DstField: "ID", Conversion: "src.ID"}}
	additions := []Mapping{{DstField: "ID", Conversion: "other.ID"}, {DstField: "Name", Conversion: "src.Name"}}
	want := []Mapping{{DstField: "ID", Conversion: "src.ID"}, {DstField: "Name", Conversion: "src.Name"}}
	if got := AppendMissingMappings(base, additions); !reflect.DeepEqual(got, want) {
		t.Fatalf("merged mappings = %#v, want %#v", got, want)
	}
}

func TestUsesPtrUtilChecksMappingExpressions(t *testing.T) {
	if UsesPtrUtil([]ConvertorFunc{{Mappings: []Mapping{{Conversion: "src.ID"}}}}) {
		t.Fatal("plain mappings do not need ptrutil")
	}
	if !UsesPtrUtil([]ConvertorFunc{{Mappings: []Mapping{{Conversion: "ptrutil.To(src.ID)"}}}}) {
		t.Fatal("ptrutil mapping must be detected")
	}
}
