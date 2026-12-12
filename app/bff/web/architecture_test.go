package web_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBFFSecurityInfrastructureLivesInPKG(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	for _, directory := range []string{"audit", "security"} {
		if _, err := os.Stat(filepath.Join(filepath.Dir(file), "internal", directory)); !os.IsNotExist(err) {
			t.Fatalf("BFF infrastructure must move to pkg/security: %s", directory)
		}
	}
}

func TestBFFDoesNotInjectUnusedDTMManager(t *testing.T) {
	files := []string{
		filepath.Join("internal", "client", "client.go"),
		filepath.Join("internal", "server", "http", "http_server.go"),
		filepath.Join("cmd", "server", "wire_gen.go"),
	}
	for _, name := range files {
		source := readBFFFile(t, strings.Split(name, string(filepath.Separator))...)
		forbidden := []string{"pkg/dtm", "pkgDtm", "dtmManager"}
		for _, item := range forbidden {
			if strings.Contains(source, item) {
				t.Fatalf("%s must not inject unused DTM manager, found %q", name, item)
			}
		}
	}
}

func TestBFFSystemExecutorsDoNotDoFullPagePermissionFiltering(t *testing.T) {
	forbidden := []string{
		"access.MaxPageSize",
		"MaxPageSize",
		"access.Paginate(",
		"func Paginate[",
	}
	files := []string{
		filepath.Join("internal", "executor", "system", "user", "user_executor.go"),
		filepath.Join("internal", "executor", "system", "role", "role_executor.go"),
		filepath.Join("internal", "executor", "system", "menu", "menu_executor.go"),
		filepath.Join("internal", "executor", "system", "dept", "dept_executor.go"),
		filepath.Join("internal", "executor", "system", "post", "post_executor.go"),
	}
	for _, name := range files {
		source := readBFFFile(t, strings.Split(name, string(filepath.Separator))...)
		for _, item := range forbidden {
			if strings.Contains(source, item) {
				t.Fatalf("%s must not pull a full page then filter/paginate in BFF, found %q", name, item)
			}
		}
	}
}

func readBFFFile(t *testing.T, parts ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test file path")
	}
	webRoot := filepath.Dir(file)
	path := filepath.Join(append([]string{webRoot}, parts...)...)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func TestBFFHasNoDTOOrUnmanagedCandidateUpload(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "internal")
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && strings.EqualFold(entry.Name(), "dto") {
			t.Errorf("BFF must use API request types, found %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "controller", "web", "stellar", "candidate", "upload_http.go")); !os.IsNotExist(err) {
		t.Fatal("unmanaged candidate upload route must not exist")
	}
	source := readBFFFile(t, "internal", "controller", "web", "stellar", "candidate", "candidate_controller.go")
	for _, forbidden := range []string{"internal/controller/web/stellar/candidate/dto", "api/stellar/service/info/", "api/stellar/service/status/", "api/stellar/service/match/", "api/stellar/service/review/", "api/stellar/service/history/", "api/stellar/service/discovery/", ".Route(", "RegisterUploadHTTP", "UploadCandidate("} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("candidate controller violates aggregate/Proto boundary: %s", forbidden)
		}
	}
}

func TestBFFSystemExecutorsHaveNoIndependentAccessPackage(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "internal", "executor", "system", "access")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("access functionality must belong to existing domain executors")
	}
}

func TestBFFServerRootContainsOnlyWireCollection(t *testing.T) {
	source := readBFFFile(t, "internal", "server", "server.go")
	file, err := parser.ParseFile(token.NewFileSet(), "server.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range file.Decls {
		if _, ok := declaration.(*ast.FuncDecl); ok {
			t.Fatal("server.go must contain only the Wire provider collection")
		}
	}
	for _, forbidden := range []string{"pkg/security", "pkg/redis", "wire.FieldsOf", "wire.Bind", "wire.Struct"} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("server providers must only assemble servers, found %s", forbidden)
		}
	}
}

func TestBFFSecurityAssemblyUsesProvidersAndHTTPInterceptor(t *testing.T) {
	for _, path := range [][]string{
		{"internal", "server", "server.go"},
		{"internal", "server", "http", "http_server.go"},
		{"cmd", "server", "wire_gen.go"},
	} {
		source := readBFFFile(t, path...)
		for _, forbidden := range []string{"NewRedisStore", "NewEdgeCredentialSource", "NewRedisNonceStore", "NewConfiguredVerifier"} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s must not use the security assembly wrapper %s", filepath.Join(path...), forbidden)
			}
		}
	}
	source := readBFFFile(t, "internal", "server", "http", "http_server.go")
	if strings.Contains(source, "ClientGetRequest") {
		t.Fatal("credential queries must belong to the HTTP interceptor rules")
	}
}

func TestHTTPServerDoesNotAssembleOperationLogClient(t *testing.T) {
	source := readBFFFile(t, "internal", "server", "http", "http_server.go")
	for _, forbidden := range []string{"/internal/client/", "api/system/service/operlog/", "OperLogClient", "NewAuditLogger", "AuditWriterFunc", "PrincipalFromContext"} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("HTTP server must only mount interceptor rules, found %s", forbidden)
		}
	}
	file, err := parser.ParseFile(token.NewFileSet(), "http_server.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Name.Name != "NewHTTPServer" {
			t.Fatalf("HTTP server must not implement interceptor rules: %s", function.Name.Name)
		}
	}
}

func TestHTTPInterceptorWireCollectionStaysAtRoot(t *testing.T) {
	source := readBFFFile(t, "internal", "server", "http", "interceptor", "interceptor.go")
	file, err := parser.ParseFile(token.NewFileSet(), "interceptor.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range file.Decls {
		if _, ok := declaration.(*ast.FuncDecl); ok {
			t.Fatal("interceptor.go must contain only the Wire collection")
		}
	}
	_, filename, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(filename), "internal", "server", "http", "interceptor")
	files, err := filepath.Glob(filepath.Join(root, "*", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, filename := range files {
		content, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(content), "github.com/goforj/wire") {
			t.Fatalf("interceptor subpackages must not declare Wire providers: %s", filename)
		}
	}
}

func TestBFFClientLinkersDoNotImplementSecurityFramework(t *testing.T) {
	for _, name := range []string{"client_client.go", "oper_log_client.go"} {
		source := readBFFFile(t, "internal", "client", "system", name)
		for _, forbidden := range []string{"pkg/security", "GetEdgeCredential", "NewEnabledClientFlagGetRequest"} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s must only forward downstream RPCs, found %q", name, forbidden)
			}
		}
	}
}

func TestOperationLogCollectionIsSeparateFromSecurity(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	repositoryRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	source, err := os.ReadFile(filepath.Join(repositoryRoot, "pkg", "log", "audit.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"pkg/security", "app/bff", "lersosa/api/"} {
		if strings.Contains(string(source), forbidden) {
			t.Fatalf("log collection must not depend on security or business APIs: %s", forbidden)
		}
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "pkg", "security", "audit.go")); !os.IsNotExist(err) {
		t.Fatal("operation log collection must belong to pkg/log")
	}
}
