package codegen

import (
	"crypto/rand"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// EntityType 实体类型枚举
// EntityType represents the type of entity for code generation.
type EntityType string

const (
	// EntityUser 用户实体
	EntityUser EntityType = "USR"
	// EntityDevice 设备实体
	EntityDevice EntityType = "DEV"
	// EntityPortForward 端口转发规则实体
	EntityPortForward EntityType = "PFR"
	// EntityIPAllocation IP分配记录实体
	EntityIPAllocation EntityType = "IPO"
)

// Generator 全局Code生成器（线程安全）
// Generator is a thread-safe global code generator.
type Generator struct {
	mu sync.Mutex
}

// NewGenerator 创建一个新的Code生成器
// NewGenerator creates a new code generator instance.
func NewGenerator() *Generator {
	return &Generator{}
}

// Generate 生成指定实体类型的全局唯一Code
// Generate creates a globally unique code for the given entity type.
//
// 格式: {PREFIX}_{ULID}
// 示例: USR_01HZXJ8K9V2Q3R4S5T6U7V8W9X
func (g *Generator) Generate(entityType EntityType) string {
	g.mu.Lock()
	defer g.mu.Unlock()

	t := time.Now().UTC()
	u := ulid.MustNew(ulid.Timestamp(t), rand.Reader)

	return fmt.Sprintf("%s_%s", entityType, u.String())
}

// Validate 验证Code格式是否合法
// Validate checks if the code format is valid.
func Validate(code string) (EntityType, error) {
	parts := strings.SplitN(code, "_", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid code format: %s", code)
	}

	prefix := EntityType(parts[0])
	switch prefix {
	case EntityUser, EntityDevice, EntityPortForward, EntityIPAllocation:
		// valid prefix
	default:
		return "", fmt.Errorf("unknown entity type: %s", prefix)
	}

	if _, err := ulid.Parse(parts[1]); err != nil {
		return "", fmt.Errorf("invalid ULID in code: %w", err)
	}

	return prefix, nil
}

// ExtractEntityType 从Code中提取实体类型（不校验ULID）
// ExtractEntityType extracts the entity type from a code without validating the ULID.
func ExtractEntityType(code string) (EntityType, bool) {
	parts := strings.SplitN(code, "_", 2)
	if len(parts) != 2 {
		return "", false
	}
	prefix := EntityType(parts[0])
	switch prefix {
	case EntityUser, EntityDevice, EntityPortForward, EntityIPAllocation:
		return prefix, true
	default:
		return "", false
	}
}

// 全局单例
// Global singleton instance.
var defaultGenerator = NewGenerator()

// Generate 使用全局默认生成器生成Code
// Generate uses the global default generator to create a code.
func Generate(entityType EntityType) string {
	return defaultGenerator.Generate(entityType)
}
