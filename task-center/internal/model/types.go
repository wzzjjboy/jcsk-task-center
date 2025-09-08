package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// JSONMap JSON映射类型
type JSONMap map[string]interface{}

// Scan 实现sql.Scanner接口
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into JSONMap", value)
	}

	return json.Unmarshal(bytes, j)
}

// Value 实现driver.Valuer接口
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// DurationSlice 时间间隔切片类型
type DurationSlice []time.Duration

// Scan 实现sql.Scanner接口
func (ds *DurationSlice) Scan(value interface{}) error {
	if value == nil {
		*ds = make(DurationSlice, 0)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into DurationSlice", value)
	}

	var strSlice []string
	if err := json.Unmarshal(bytes, &strSlice); err != nil {
		return err
	}

	*ds = make(DurationSlice, len(strSlice))
	for i, str := range strSlice {
		duration, err := time.ParseDuration(str)
		if err != nil {
			return fmt.Errorf("invalid duration format: %s", str)
		}
		(*ds)[i] = duration
	}

	return nil
}

// Value 实现driver.Valuer接口
func (ds DurationSlice) Value() (driver.Value, error) {
	if ds == nil {
		return nil, nil
	}

	strSlice := make([]string, len(ds))
	for i, duration := range ds {
		strSlice[i] = duration.String()
	}

	return json.Marshal(strSlice)
}

// MarshalJSON 实现json.Marshaler接口
func (ds DurationSlice) MarshalJSON() ([]byte, error) {
	strSlice := make([]string, len(ds))
	for i, duration := range ds {
		strSlice[i] = duration.String()
	}
	return json.Marshal(strSlice)
}

// UnmarshalJSON 实现json.Unmarshaler接口
func (ds *DurationSlice) UnmarshalJSON(data []byte) error {
	var strSlice []string
	if err := json.Unmarshal(data, &strSlice); err != nil {
		return err
	}

	*ds = make(DurationSlice, len(strSlice))
	for i, str := range strSlice {
		duration, err := time.ParseDuration(str)
		if err != nil {
			return fmt.Errorf("invalid duration format: %s", str)
		}
		(*ds)[i] = duration
	}

	return nil
}

// ToStringSlice 转换为字符串切片
func (ds DurationSlice) ToStringSlice() []string {
	result := make([]string, len(ds))
	for i, duration := range ds {
		result[i] = duration.String()
	}
	return result
}

// FromStringSlice 从字符串切片创建
func (ds *DurationSlice) FromStringSlice(strSlice []string) error {
	*ds = make(DurationSlice, len(strSlice))
	for i, str := range strSlice {
		duration, err := time.ParseDuration(str)
		if err != nil {
			return fmt.Errorf("invalid duration format: %s", str)
		}
		(*ds)[i] = duration
	}
	return nil
}

// Total 计算总时长
func (ds DurationSlice) Total() time.Duration {
	var total time.Duration
	for _, duration := range ds {
		total += duration
	}
	return total
}

// IsEmpty 检查是否为空
func (ds DurationSlice) IsEmpty() bool {
	return len(ds) == 0
}

// Len 返回长度
func (ds DurationSlice) Len() int {
	return len(ds)
}

// Get 安全获取指定索引的时长
func (ds DurationSlice) Get(index int) (time.Duration, bool) {
	if index < 0 || index >= len(ds) {
		return 0, false
	}
	return ds[index], true
}
