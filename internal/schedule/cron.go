package schedule

// cron.go — a self-contained 5-field cron expression engine for project
// schedules (openspec add-scheduling): minute hour day-of-month month
// day-of-week, local time. No seconds field, no years, no @macros, no
// nicknames — the maintenance-window vocabulary is every-N+anchor; cron
// covers the "0 2 * * 1-5" class of user-facing cadences. The grammar
// per field: "*", "*/step", "a", "a-b", "a-b/step", and comma-separated
// lists of those. Day-of-week is 0-6 with BOTH 0 and 7 meaning Sunday
// (the two conventions users actually type).
//
// Day semantics follow vixie cron: when BOTH day-of-month and day-of-
// week are restricted (neither "*"), a day matches when EITHER matches;
// when only one is restricted, that one decides. "0 0 31 * *" fires on
// the 31st; "0 0 * * 0" on Sundays; "0 0 31 * 0" on whichever of the
// two lands — never both in one month unless they collide.
//
// Next() walks field-wise (month → day → hour → minute) with a 4-year
// bound — enough to cover a Feb-29-only expression finding its slot.

import (
	"fmt"
	"strings"
	"time"
)

// cronField describes one cron field's parsing domain.
type cronField struct {
	name string
	lo   int // inclusive
	hi   int // inclusive
}

var (
	fMinute = cronField{"minute", 0, 59}
	fHour   = cronField{"hour", 0, 23}
	fDom    = cronField{"day-of-month", 1, 31}
	fMonth  = cronField{"month", 1, 12}
	fDow    = cronField{"day-of-week", 0, 7} // 0 and 7 both Sunday
)

// cronSpec is a parsed expression: one bitmap per field (bit i set =
// value i matches) plus the star flags that decide vixie day semantics.
type cronSpec struct {
	minute, hour, dom, month, dow uint64
	domStar, dowStar              bool
}

// parseCron parses a 5-field expression ("m h dom mon dow").
func parseCron(expr string) (*cronSpec, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf(
			"schedule: cron must have exactly 5 fields (minute hour day-of-month month day-of-week), got %d in %q",
			len(fields), expr)
	}
	sp := &cronSpec{}
	var err error
	if sp.minute, err = parseCronField(fields[0], fMinute); err != nil {
		return nil, err
	}
	if sp.hour, err = parseCronField(fields[1], fHour); err != nil {
		return nil, err
	}
	if sp.dom, sp.domStar, err = parseCronDayField(fields[2], fDom); err != nil {
		return nil, err
	}
	if sp.month, err = parseCronField(fields[3], fMonth); err != nil {
		return nil, err
	}
	if sp.dow, sp.dowStar, err = parseCronDayField(fields[4], fDow); err != nil {
		return nil, err
	}
	// Normalize Sunday: fold a set 7 into bit 0 so day matching is single-
	// lookups. (dow hi=7 lets "7" parse; only 0 matches after the fold.)
	if sp.dow&(1<<7) != 0 {
		sp.dow |= 1
	}
	return sp, nil
}

// parseCronField parses one field into its bitmap (star → full range).
func parseCronField(s string, f cronField) (uint64, error) {
	set, _, err := parseCronFieldStar(s, f)
	return set, err
}

// parseCronDayField is the day fields' lane: it also reports whether the
// field was "*" (the vixie day-semantics flag).
func parseCronDayField(s string, f cronField) (set uint64, star bool, err error) {
	return parseCronFieldStar(s, f)
}

func parseCronFieldStar(s string, f cronField) (uint64, bool, error) {
	if s == "*" {
		return rangeBits(f.lo, f.hi), true, nil
	}
	var set uint64
	for _, part := range strings.Split(s, ",") {
		if part == "" {
			return 0, false, fmt.Errorf("schedule: cron %s field %q has an empty list element", f.name, s)
		}
		lo, hi := f.lo, f.hi
		step := 1
		rangePart := part
		if i := strings.IndexByte(part, '/'); i >= 0 {
			rangePart = part[:i]
			n, err := atoi(part[i+1:])
			if err != nil || n < 1 {
				return 0, false, fmt.Errorf("schedule: cron %s field %q has a bad step (want /N with N ≥ 1)", f.name, s)
			}
			step = n
		}
		switch {
		case rangePart == "*":
			// "*/n" — the whole range, stepped.
		case strings.Contains(rangePart, "-"):
			bounds := strings.SplitN(rangePart, "-", 2)
			a, err1 := atoi(bounds[0])
			b, err2 := atoi(bounds[1])
			if err1 != nil || err2 != nil || a > b {
				return 0, false, fmt.Errorf("schedule: cron %s field %q has a bad range (want a-b with a ≤ b)", f.name, s)
			}
			if a < f.lo || b > f.hi {
				return 0, false, fmt.Errorf("schedule: cron %s field %q is out of range (%d-%d)", f.name, s, f.lo, f.hi)
			}
			lo, hi = a, b
		default:
			v, err := atoi(rangePart)
			if err != nil {
				return 0, false, fmt.Errorf("schedule: cron %s field %q is not a number, range or step", f.name, s)
			}
			if v < f.lo || v > f.hi {
				return 0, false, fmt.Errorf("schedule: cron %s field %q is out of range (%d-%d)", f.name, s, f.lo, f.hi)
			}
			lo, hi = v, v
		}
		for v := lo; v <= hi; v += step {
			set |= 1 << uint(v)
		}
	}
	if set == 0 {
		return 0, false, fmt.Errorf("schedule: cron %s field %q matches nothing", f.name, s)
	}
	return set, false, nil
}

// rangeBits sets bits lo..hi inclusive.
func rangeBits(lo, hi int) uint64 {
	var set uint64
	for v := lo; v <= hi; v++ {
		set |= 1 << uint(v)
	}
	return set
}

func atoi(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("not a number: %q", s)
		}
		n = n*10 + int(c-'0')
		if n > 1<<30 {
			return 0, fmt.Errorf("too large: %q", s)
		}
	}
	return n, nil
}

func (sp *cronSpec) has(set uint64, v int) bool { return set&(1<<uint(v)) != 0 }

// dayMatches applies the vixie day rule for one date.
func (sp *cronSpec) dayMatches(t time.Time) bool {
	domOK := sp.has(sp.dom, t.Day())
	// Go's Weekday: Sunday = 0 — matches cron's 0 directly.
	dowOK := sp.has(sp.dow, int(t.Weekday()))
	if !sp.domStar && !sp.dowStar {
		return domOK || dowOK // both restricted: either matches
	}
	if sp.domStar {
		return dowOK
	}
	return domOK
}

// Next returns the first matching local time strictly after t (seconds
// zeroed), or the zero Time when no match exists within the 4-year
// bound (possible only for degenerate expressions whose fields are
// mutually exclusive across years — still refused quietly, not hung).
func (sp *cronSpec) Next(after time.Time) time.Time {
	t := after.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(4, 0, 0)
	for t.Before(limit) {
		if !sp.has(sp.month, int(t.Month())) {
			t = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location()).AddDate(0, 1, 0)
			continue
		}
		if !sp.dayMatches(t) {
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).AddDate(0, 0, 1)
			continue
		}
		if !sp.has(sp.hour, t.Hour()) {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location()).Add(time.Hour)
			continue
		}
		if !sp.has(sp.minute, t.Minute()) {
			t = t.Add(time.Minute)
			continue
		}
		return t
	}
	return time.Time{}
}
