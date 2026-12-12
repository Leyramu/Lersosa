package snowflake

import (
	"errors"
	"strconv"
	"sync"
	"testing"
)

func TestResolveNodeIDUsesValidEnvironmentOverride(t *testing.T) {
	nodeID, err := resolveNodeID(nodeIdentityResolver{
		lookupEnv: func(key string) (string, bool) {
			if key != snowflakeNodeIDEnv {
				t.Fatalf("environment key = %q, want %q", key, snowflakeNodeIDEnv)
			}
			return "1023", true
		},
		hostname: func() (string, error) {
			t.Fatal("hostname fallback called with environment override")
			return "", nil
		},
		processID: func() int {
			t.Fatal("process fallback called with environment override")
			return 0
		},
	})
	if err != nil {
		t.Fatalf("resolveNodeID() error = %v", err)
	}
	if nodeID != 1023 {
		t.Fatalf("resolveNodeID() = %d, want 1023", nodeID)
	}
}

func TestResolveNodeIDRejectsInvalidEnvironmentOverride(t *testing.T) {
	for _, value := range []string{"-1", "1024", "invalid"} {
		t.Run(value, func(t *testing.T) {
			_, err := resolveNodeID(nodeIdentityResolver{
				lookupEnv: func(string) (string, bool) {
					return value, true
				},
			})
			if err == nil {
				t.Fatalf("resolveNodeID(%q) error = nil", value)
			}
		})
	}
}

func TestResolveNodeIDFallbackIsDeterministic(t *testing.T) {
	resolver := nodeIdentityResolver{
		lookupEnv: func(string) (string, bool) {
			return "", false
		},
		hostname: func() (string, error) {
			return "test-host", nil
		},
		processID: func() int {
			return 4321
		},
	}
	first, err := resolveNodeID(resolver)
	if err != nil {
		t.Fatalf("first resolveNodeID() error = %v", err)
	}
	second, err := resolveNodeID(resolver)
	if err != nil {
		t.Fatalf("second resolveNodeID() error = %v", err)
	}
	if first != second {
		t.Fatalf("fallback node IDs = %d and %d, want deterministic", first, second)
	}
	if first < 0 || first > nodeMask {
		t.Fatalf("fallback node ID = %d, want 0..%d", first, nodeMask)
	}
}

func TestResolveNodeIDReturnsHostnameError(t *testing.T) {
	wantErr := errors.New("hostname unavailable")
	_, err := resolveNodeID(nodeIdentityResolver{
		lookupEnv: func(string) (string, bool) {
			return "", false
		},
		hostname: func() (string, error) {
			return "", wantErr
		},
		processID: func() int {
			return 1
		},
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("resolveNodeID() error = %v, want %v", err, wantErr)
	}
}

func TestGeneratorUsesStandardTimestampNodeSequenceLayout(t *testing.T) {
	if timestampBits+nodeBits+sequenceBits != 63 {
		t.Fatalf(
			"layout bits = %d+%d+%d, want 63",
			timestampBits,
			nodeBits,
			sequenceBits,
		)
	}
	now := defaultEpochMillis + 100
	generator := newGenerator(
		513,
		func() int64 { return now },
		func(lastTimestamp int64) int64 {
			t.Fatalf("wait called before sequence exhaustion at %d", lastTimestamp)
			return 0
		},
	)

	first := generator.generateInt64()
	second := generator.generateInt64()
	if first>>timestampShift != 100 || second>>timestampShift != 100 {
		t.Fatalf(
			"timestamps = %d, %d, want 100",
			first>>timestampShift,
			second>>timestampShift,
		)
	}
	if got := (first >> nodeShift) & nodeMask; got != 513 {
		t.Fatalf("node ID = %d, want 513", got)
	}
	if first&sequenceMask != 0 {
		t.Fatalf("first sequence = %d, want 0", first&sequenceMask)
	}
	if second&sequenceMask != 1 {
		t.Fatalf("second sequence = %d, want 1", second&sequenceMask)
	}
}

func TestConfiguredNodeIDsProduceDifferentIDs(t *testing.T) {
	now := defaultEpochMillis + 150
	first := newGenerator(
		1,
		func() int64 { return now },
		func(int64) int64 { return now + 1 },
	).generateInt64()
	second := newGenerator(
		2,
		func() int64 { return now },
		func(int64) int64 { return now + 1 },
	).generateInt64()
	if first == second {
		t.Fatalf("node 1 and node 2 generated the same ID %d", first)
	}
	if got := (first >> nodeShift) & nodeMask; got != 1 {
		t.Fatalf("first node bits = %d, want 1", got)
	}
	if got := (second >> nodeShift) & nodeMask; got != 2 {
		t.Fatalf("second node bits = %d, want 2", got)
	}
}

func TestGeneratorWaitsForNextMillisecondAfterSequenceWrapAtCurrentClock(t *testing.T) {
	now := defaultEpochMillis + 200
	waitCalls := 0
	generator := newGenerator(
		7,
		func() int64 { return now },
		func(lastTimestamp int64) int64 {
			waitCalls++
			if lastTimestamp != now {
				t.Fatalf("wait last timestamp = %d, want %d", lastTimestamp, now)
			}
			now++
			return now
		},
	)
	generator.lastTimestamp = now
	generator.sequence = sequenceMask - 1

	lastInMillisecond := generator.generateInt64()
	firstInNextMillisecond := generator.generateInt64()
	if got := lastInMillisecond & sequenceMask; got != sequenceMask {
		t.Fatalf("last sequence = %d, want %d", got, sequenceMask)
	}
	if got := firstInNextMillisecond & sequenceMask; got != 0 {
		t.Fatalf("wrapped sequence = %d, want 0", got)
	}
	if got := firstInNextMillisecond >> timestampShift; got != 201 {
		t.Fatalf("next timestamp = %d, want 201", got)
	}
	if waitCalls != 1 {
		t.Fatalf("wait calls = %d, want 1", waitCalls)
	}
}

func TestGeneratorDoesNotMoveBackwardWhenClockRegresses(t *testing.T) {
	now := defaultEpochMillis + 300
	generator := newGenerator(
		3,
		func() int64 { return now },
		func(lastTimestamp int64) int64 { return lastTimestamp + 1 },
	)

	first := generator.generateInt64()
	now--
	second := generator.generateInt64()
	if second <= first {
		t.Fatalf("second ID = %d, want greater than first ID %d", second, first)
	}
	if got := second >> timestampShift; got != 300 {
		t.Fatalf("regressed timestamp = %d, want logical timestamp 300", got)
	}
}

func TestGeneratorAdvancesLogicalTimeAcrossLargeClockRegression(t *testing.T) {
	now := defaultEpochMillis + 500
	waitCalls := 0
	generator := newGenerator(
		9,
		func() int64 { return now },
		func(int64) int64 {
			waitCalls++
			return now
		},
	)

	first := generator.generateInt64()
	now = defaultEpochMillis + 1
	var last int64
	for range 4097 {
		last = generator.generateInt64()
	}
	if last <= first {
		t.Fatalf("last ID = %d, want greater than first ID %d", last, first)
	}
	if got := last >> timestampShift; got != 501 {
		t.Fatalf("logical timestamp = %d, want 501", got)
	}
	if got := last & sequenceMask; got != 1 {
		t.Fatalf("sequence after logical advance = %d, want 1", got)
	}
	if waitCalls != 0 {
		t.Fatalf("wait calls during clock regression = %d, want 0", waitCalls)
	}
}

func TestGeneratorProducesUniqueIDsConcurrentlyAcross4096Boundary(t *testing.T) {
	now := defaultEpochMillis + 400
	generator := newGenerator(
		11,
		func() int64 { return now },
		func(int64) int64 {
			now++
			return now
		},
	)

	const count = 4097
	ids := make(chan int64, count)
	var waitGroup sync.WaitGroup
	waitGroup.Add(count)
	for range count {
		go func() {
			defer waitGroup.Done()
			ids <- generator.generateInt64()
		}()
	}
	waitGroup.Wait()
	close(ids)

	seen := make(map[int64]struct{}, count)
	for id := range ids {
		if _, duplicate := seen[id]; duplicate {
			t.Fatalf("duplicate ID generated: %d", id)
		}
		seen[id] = struct{}{}
	}
	if len(seen) != count {
		t.Fatalf("unique IDs = %d, want %d", len(seen), count)
	}
}

func TestGeneratePreservesNumericStringAPI(t *testing.T) {
	value := Generate()
	if _, err := strconv.ParseInt(value, 10, 64); err != nil {
		t.Fatalf("Generate() = %q, want int64 string: %v", value, err)
	}
}
