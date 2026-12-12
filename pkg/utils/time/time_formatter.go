package timeutil

import "time"

// FormatOptionalDateTime 按 2006-01-02 15:04:05 格式化可选时间；nil 或零时间返回 nil。
func FormatOptionalDateTime(value *time.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	formatted := value.Format("2006-01-02 15:04:05")
	return &formatted
}
