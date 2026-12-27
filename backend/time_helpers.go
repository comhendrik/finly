package backend

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func parseMonth(raw string) time.Time {
	month, err := time.Parse("2006-01", raw)
	if err != nil {
		return time.Now()
	}
	return month
}

func monthLabel(month time.Time) string {
	names := []string{
		"Januar", "Februar", "März", "April", "Mai", "Juni",
		"Juli", "August", "September", "Oktober", "November", "Dezember",
	}
	return fmt.Sprintf("%s %d", names[month.Month()-1], month.Year())
}

// periodLabel names a month key such as "2026-01"; a plain year stays as it is.
func periodLabel(key string) string {
	month, err := time.Parse("2006-01", key)
	if err != nil {
		return key
	}
	return monthLabel(month)
}

func monthShort(month time.Time) string {
	names := []string{
		"Jan", "Feb", "Mär", "Apr", "Mai", "Jun",
		"Jul", "Aug", "Sep", "Okt", "Nov", "Dez",
	}
	return fmt.Sprintf("%s %d", names[month.Month()-1], month.Year())
}

func parseAmount(raw string) float64 {
	value, _ := strconv.ParseFloat(strings.ReplaceAll(raw, ",", "."), 64)
	return value
}

// germanDate formats "2026-12-27" as "27.12.2026". Other text stays unchanged.
func germanDate(raw string) string {
	date, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return raw
	}
	return date.Format("02.01.2006")
}

// germanMoney formats 1234.5 as "1.234,50".
func germanMoney(value float64) string {
	text := strconv.FormatFloat(value, 'f', 2, 64)
	sign := ""
	if strings.HasPrefix(text, "-") {
		text = text[1:]
		if text != "0.00" {
			sign = "-"
		}
	}
	whole, cents, _ := strings.Cut(text, ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "." + whole[i:]
	}
	return sign + whole + "," + cents
}

func newID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}
