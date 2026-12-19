package store

import "time"

// nextDayKey 返回 day 的下一天字符串，用于把 substr(col,1,10)<=day 改写为
// col < nextDay 的可走索引范围查询。历史时间字段同时存在 19 位与 RFC3339 格式，
// 但都以 YYYY-MM-DD 开头，因此字符串范围比较对两种格式都成立。
func nextDayKey(day string) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		// 非标准日期时用高位字符兜底，仍覆盖该日期前缀的全部字符串。
		return day + "~"
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02")
}
