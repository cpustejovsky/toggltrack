package record

import (
	"math"
)

type Record struct {
	name    string
	hours   int
	minutes int
}

func New(name string, hr, min float64) Record {
	hrInt := int(math.Floor(hr))

	minInt := int(min) + (int(hr*60.0) - hrInt*60)
	return Record{
		name:    name,
		hours:   hrInt,
		minutes: minInt,
	}
}

func (r Record) Name() string { return r.name }

func (r Record) TotalMinutes() float64 { return float64(r.hours*60 + r.minutes) }
