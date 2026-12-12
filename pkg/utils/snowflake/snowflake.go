package snowflake

import (
	"fmt"
	"hash/fnv"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const minSnowflakeLength = 16

const (
	defaultEpochMillis = int64(1288834974657) // Twitter snowflake epoch: 2010-11-04 01:42:54.657 UTC
	snowflakeNodeIDEnv = "LERSOSA_SNOWFLAKE_NODE_ID"
	sequenceBits       = uint(12)
	nodeBits           = uint(10)
	timestampBits      = uint(41)
	nodeShift          = sequenceBits
	timestampShift     = sequenceBits + nodeBits
	sequenceMask       = int64(4095)
	nodeMask           = int64(1023)
)

type generator struct {
	mu             sync.Mutex
	nodeID         int64
	lastTimestamp  int64
	sequence       int64
	nowMillis      func() int64
	waitNextMillis func(int64) int64
}

type nodeIdentityResolver struct {
	lookupEnv func(string) (string, bool)
	hostname  func() (string, error)
	processID func() int
}

var defaultGenerator = newGenerator(
	mustResolveNodeID(nodeIdentityResolver{
		lookupEnv: os.LookupEnv,
		hostname:  os.Hostname,
		processID: os.Getpid,
	}),
	time.Now().UnixMilli,
	waitForNextMillis,
)

func newGenerator(
	nodeID int64,
	nowMillis func() int64,
	waitNextMillis func(int64) int64,
) *generator {
	if nodeID < 0 || nodeID > nodeMask {
		panic(fmt.Sprintf("snowflake node ID %d is outside 0..%d", nodeID, nodeMask))
	}
	return &generator{
		nodeID:         nodeID,
		nowMillis:      nowMillis,
		waitNextMillis: waitNextMillis,
	}
}

func resolveNodeID(resolver nodeIdentityResolver) (int64, error) {
	if resolver.lookupEnv != nil {
		if value, ok := resolver.lookupEnv(snowflakeNodeIDEnv); ok {
			nodeID, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil || nodeID < 0 || nodeID > nodeMask {
				return 0, fmt.Errorf(
					"%s must be an integer between 0 and %d",
					snowflakeNodeIDEnv,
					nodeMask,
				)
			}
			return nodeID, nil
		}
	}
	if resolver.hostname == nil || resolver.processID == nil {
		return 0, fmt.Errorf("snowflake node identity resolver is incomplete")
	}
	hostname, err := resolver.hostname()
	if err != nil {
		return 0, fmt.Errorf("resolve snowflake hostname: %w", err)
	}
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(hostname))
	_, _ = hash.Write([]byte{0})
	_, _ = hash.Write([]byte(strconv.Itoa(resolver.processID())))
	return int64(hash.Sum32()) & nodeMask, nil
}

func mustResolveNodeID(resolver nodeIdentityResolver) int64 {
	nodeID, err := resolveNodeID(resolver)
	if err != nil {
		panic(err)
	}
	return nodeID
}

func waitForNextMillis(lastTimestamp int64) int64 {
	timestamp := time.Now().UnixMilli()
	for timestamp <= lastTimestamp {
		time.Sleep(time.Millisecond)
		timestamp = time.Now().UnixMilli()
	}
	return timestamp
}

// GenerateInt64 生成本项目使用的 int64 雪花 ID。
func GenerateInt64() int64 {
	return defaultGenerator.generateInt64()
}

func (generator *generator) generateInt64() int64 {
	generator.mu.Lock()
	defer generator.mu.Unlock()

	timestamp := generator.nowMillis()
	switch {
	case timestamp > generator.lastTimestamp:
		generator.sequence = 0
	case timestamp == generator.lastTimestamp:
		if generator.sequence == sequenceMask {
			timestamp = generator.waitNextMillis(generator.lastTimestamp)
			for timestamp <= generator.lastTimestamp {
				timestamp = generator.waitNextMillis(generator.lastTimestamp)
			}
			generator.sequence = 0
		} else {
			generator.sequence++
		}
	case generator.sequence == sequenceMask:
		timestamp = generator.lastTimestamp + 1
		generator.sequence = 0
	default:
		timestamp = generator.lastTimestamp
		generator.sequence++
	}
	generator.lastTimestamp = timestamp
	return ((timestamp - defaultEpochMillis) << timestampShift) |
		(generator.nodeID << nodeShift) |
		generator.sequence
}

// Generate 生成本项目使用的数字字符串雪花 ID。
func Generate() string {
	return strconv.FormatInt(GenerateInt64(), 10)
}

// Normalize 清洗雪花 ID 字符串。
func Normalize(value string) string {
	return strings.TrimSpace(value)
}

// Validate 校验雪花 ID 是否为纯数字字符串。
func Validate(fieldName, value string) (string, error) {
	normalized := Normalize(value)
	if normalized == "" {
		return "", fmt.Errorf("%s不能为空", fieldName)
	}
	if len(normalized) < minSnowflakeLength {
		return "", fmt.Errorf("%s格式错误", fieldName)
	}
	for _, char := range normalized {
		if !unicode.IsDigit(char) {
			return "", fmt.Errorf("%s格式错误", fieldName)
		}
	}
	return normalized, nil
}

// ValidateInt64 校验 int64 雪花 ID。
func ValidateInt64(fieldName string, value int64) (int64, error) {
	if value == 0 {
		return 0, fmt.Errorf("%s不能为空", fieldName)
	}
	normalized := strconv.FormatInt(value, 10)
	if len(normalized) < minSnowflakeLength || value < 0 {
		return 0, fmt.Errorf("%s格式错误", fieldName)
	}
	return value, nil
}

// ValidateOptional 校验可选雪花 ID；空值直接返回空字符串。
func ValidateOptional(fieldName, value string) (string, error) {
	normalized := Normalize(value)
	if normalized == "" {
		return "", nil
	}
	return Validate(fieldName, normalized)
}

// ValidateOptionalInt64 校验可选 int64 雪花 ID；0 值直接返回 0。
func ValidateOptionalInt64(fieldName string, value int64) (int64, error) {
	if value == 0 {
		return 0, nil
	}
	return ValidateInt64(fieldName, value)
}

// ValidateSlice 校验雪花 ID 集合。
func ValidateSlice(fieldName string, values []string) ([]string, error) {
	if len(values) == 0 {
		return values, nil
	}
	ids := make([]string, 0, len(values))
	for _, value := range values {
		id, err := Validate(fieldName, value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ValidateInt64Slice 校验 int64 雪花 ID 集合。
func ValidateInt64Slice(fieldName string, values []int64) ([]int64, error) {
	if len(values) == 0 {
		return values, nil
	}
	ids := make([]int64, 0, len(values))
	for _, value := range values {
		id, err := ValidateInt64(fieldName, value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ValidateRequiredInt64Slice 校验必填的 int64 雪花 ID 集合。
func ValidateRequiredInt64Slice(fieldName string, values []int64) ([]int64, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("%s不能为空", fieldName)
	}
	return ValidateInt64Slice(fieldName, values)
}

// ValidateOptionalCSV 校验逗号分隔的可选雪花 ID 字符串。
func ValidateOptionalCSV(fieldName, value string) (string, error) {
	normalized := Normalize(value)
	if normalized == "" {
		return "", nil
	}
	items := strings.Split(normalized, ",")
	ids := make([]string, 0, len(items))
	for _, item := range items {
		id, err := Validate(fieldName, item)
		if err != nil {
			return "", err
		}
		ids = append(ids, id)
	}
	return strings.Join(ids, ","), nil
}

// IsValid 判断雪花 ID 是否有效。
func IsValid(value string) bool {
	_, err := Validate("雪花 ID", value)
	return err == nil
}
