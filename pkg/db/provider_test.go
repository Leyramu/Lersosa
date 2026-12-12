package db

import (
	"io"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/leyramu/lersosa/pkg/log"
)

type runtimeTestConfig struct{}

func (runtimeTestConfig) GetDriver() string                        { return "postgres" }
func (runtimeTestConfig) GetSource() string                        { return "search_path=runtime_only_test" }
func (runtimeTestConfig) GetMaxOpenConns() int32                   { return 2 }
func (runtimeTestConfig) GetMaxIdleConns() int32                   { return 1 }
func (runtimeTestConfig) GetConnMaxLifetime() *durationpb.Duration { return nil }

func TestRuntimeClientSkipsMigrationAndDefaultClientStillMigrates(t *testing.T) {
	previous := entClientSingleton
	t.Cleanup(func() { entClientSingleton = previous })
	logger := log.NewStdLogger(io.Discard)

	entClientSingleton = &EntClient{}
	client, err := NewEntClientWithoutMigration(runtimeTestConfig{}, logger)
	if err != nil {
		t.Fatalf("runtime client must initialize without schema migration: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if entClientSingleton.GetSQLDB().Stats().OpenConnections != 0 {
		t.Fatal("runtime initialization must not execute database statements")
	}

	entClientSingleton = &EntClient{}
	_, err = NewEntClient(runtimeTestConfig{}, logger)
	if err == nil || !strings.Contains(err.Error(), "no ent tables found") {
		t.Fatalf("default client must retain schema migration: %v", err)
	}
	_ = entClientSingleton.GetEntClient().Close()
}
