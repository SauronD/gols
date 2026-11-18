package common

import "time"

// 返回东八区的日期和时间(时-分-秒)
func TransTime(t time.Time) (string, string) {
	loc := time.FixedZone("CST", 8*3600)
	date := t.In(loc).Format("2006-01-02")
	clock := t.In(loc).Format("15:04:05")
	return date, clock
}
