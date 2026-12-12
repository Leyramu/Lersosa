package adapter

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestDtoFilesContainSingleRootDtoWithConstructor(t *testing.T) {
	assertDtoFilesContainSingleRootDtoWithConstructor(t, ".")
}

func assertDtoFilesContainSingleRootDtoWithConstructor(t *testing.T, root string) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		clean := filepath.ToSlash(path)
		if !strings.Contains(clean, "/dto/") || strings.Contains(clean, "/dto/co/") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		var structs []string
		constructors := map[string]struct{}{}
		for _, declaration := range file.Decls {
			if function, ok := declaration.(*ast.FuncDecl); ok {
				constructors[function.Name.Name] = struct{}{}
				continue
			}
			general, ok := declaration.(*ast.GenDecl)
			if !ok || general.Tok != token.TYPE {
				continue
			}
			for _, spec := range general.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, ok := typeSpec.Type.(*ast.StructType); ok {
					structs = append(structs, typeSpec.Name.Name)
				}
			}
		}
		if len(structs) == 0 {
			return nil
		}
		if len(structs) != 1 {
			t.Errorf("%s must contain exactly one root Cmd/Qry DTO struct, got %v", clean, structs)
			return nil
		}
		if _, ok := constructors["New"+structs[0]]; !ok {
			t.Errorf("%s DTO %s must have constructor New%s", clean, structs[0], structs[0])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
