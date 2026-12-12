package uuid

import (
	"fmt"

	"github.com/google/uuid"
)

// ParseWithValidation 解析 UUID 字符串并进行验证，如果无效则返回错误。
func ParseWithValidation(fieldName, fieldValue string) (uuid.UUID, error) {
	id, err := uuid.Parse(fieldValue)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s格式错误", fieldName)
	}
	return id, nil
}

// MustParse 解析 UUID 字符串，如果无效则返回错误
func MustParse(fieldName, fieldValue string) (uuid.UUID, error) {
	id, err := uuid.Parse(fieldValue)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// Parser UUID 解析器，支持链式调用和延迟错误处理
type Parser struct {
	err error
}

// NewParser 创建一个新的 UUID 解析器。
func NewParser() *Parser {
	return &Parser{}
}

// Parse 解析 UUID 字符串，如果之前已经发生错误则跳过解析
func (p *Parser) Parse(fieldName, fieldValue string) uuid.UUID {
	if p.err != nil {
		return uuid.Nil
	}
	id, err := uuid.Parse(fieldValue)
	if err != nil {
		p.err = fmt.Errorf("%s格式错误", fieldName)
		return uuid.Nil
	}
	return id
}

// Error 返回解析过程中发生的错误
func (p *Parser) Error() error {
	return p.err
}
