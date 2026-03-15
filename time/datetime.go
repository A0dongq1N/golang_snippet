// Package timesnippet provides custom date/time types and utilities for JSON/SQL serialization.
package timesnippet

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

const TimeFormat = "2006-01-02 15:04:05"

// TrimTime 去除时间的毫秒
func TrimTime(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, t.Location())
}

type DateTime struct {
	t time.Time
}

func NewDateTime(t time.Time) DateTime {
	return DateTime{t: TrimTime(t)}
}

// ParseDateTime 将 "2006-01-02 15:04:05" 格式的字符串解析为 DateTime
func ParseDateTime(s string) (DateTime, error) {
	t, err := time.Parse(TimeFormat, s)
	if err != nil {
		return DateTime{}, err
	}
	return NewDateTime(t), nil
}

func (d DateTime) assert() {
	if d.t.Nanosecond() != 0 {
		// should not happen
		panic("nanosecond is not zero")
	}
}

func (d DateTime) Time() time.Time {
	d.assert()
	return d.t
}

func (d DateTime) Format(layout string) string {
	return d.Time().Format(layout)
}

func (d DateTime) IsZero() bool {
	return d.Time().IsZero()
}

func (d DateTime) Equal(other DateTime) bool {
	return d.Time().Equal(other.Time())
}

func (d DateTime) Before(other DateTime) bool {
	return d.Time().Before(other.Time())
}

func (d DateTime) After(other DateTime) bool {
	return d.Time().After(other.Time())
}

func (d DateTime) Add(dur time.Duration) DateTime {
	return NewDateTime(d.Time().Add(dur))
}

func (d DateTime) AddDate(years int, months int, days int) DateTime {
	return NewDateTime(d.Time().AddDate(years, months, days))
}

func (d DateTime) Sub(other DateTime) time.Duration {
	return d.Time().Sub(other.Time())
}

func (d DateTime) SubDate(years int, months int, days int) DateTime {
	return NewDateTime(d.Time().AddDate(-years, -months, -days))
}

func (d DateTime) Year() int {
	return d.Time().Year()
}

func (d DateTime) Month() time.Month {
	return d.Time().Month()
}

func (d DateTime) Day() int {
	return d.Time().Day()
}

func (d DateTime) Hour() int {
	return d.Time().Hour()
}

func (d DateTime) Minute() int {
	return d.Time().Minute()
}

func (d DateTime) Second() int {
	return d.Time().Second()
}

func (d DateTime) Unix() int64 {
	return d.Time().Unix()
}

func (d DateTime) UnixNano() int64 {
	return d.Time().UnixNano()
}

func (d DateTime) UnixMilli() int64 {
	return d.Time().UnixMilli()
}

func (d DateTime) UnixMicro() int64 {
	return d.Time().UnixMicro()
}

func (d DateTime) MarshalBinary() ([]byte, error) {
	return d.Time().MarshalBinary()
}

func (d DateTime) MarshalJSON() ([]byte, error) {
	return d.Time().MarshalJSON()
}

func (d DateTime) MarshalText() ([]byte, error) {
	return d.Time().MarshalText()
}

func (d DateTime) String() string {
	return fmt.Sprintf("DateTime{%s}", d.Format(TimeFormat))
}

// Scan implements the Scanner interface.
func (d *DateTime) Scan(value any) error {
	if value == nil {
		return errors.New("sql: Scan called on nil DateTime")
	}
	if value, ok := value.(time.Time); ok {
		d.t = TrimTime(value)
		return nil
	}
	return fmt.Errorf("sql: cannot convert %T to DateTime", value)
}

// Value implements the driver Valuer interface.
func (d DateTime) Value() (driver.Value, error) {
	return d.Time(), nil
}

type NullDateTime struct {
	Time  DateTime
	Valid bool
}

func (n NullDateTime) Value() (driver.Value, error) {
	if !n.Valid {
		return nil, nil
	}
	return n.Time.Value()
}

func (n *NullDateTime) Scan(value any) error {
	if value == nil {
		n.Valid = false
		return nil
	}
	n.Valid = true
	return n.Time.Scan(value)
}

func (n *NullDateTime) String() string {
	if !n.Valid {
		return "NullDateTime{<nil>}"
	}
	return fmt.Sprintf("NullDateTime{%s}", n.Time.String())
}
