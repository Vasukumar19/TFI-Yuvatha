package scoring

import "time"

// IST is fixed UTC+05:30 (Asia/Kolkata has no DST; no external tzdata required).
var IST = time.FixedZone("IST", 5*3600+30*60)

// ISTDayString returns the YYYY-MM-DD calendar date in Asia/Kolkata (resets 00:00 IST).
func ISTDayString(t time.Time) string {
	return t.In(IST).Format("2006-01-02")
}

// ISTWeekStartString returns Monday 00:00 IST YYYY-MM-DD for the week containing t.
func ISTWeekStartString(t time.Time) string {
	in := t.In(IST)
	offset := (int(in.Weekday()) + 6) % 7 // Mon=0 .. Sun=6
	mon := time.Date(in.Year(), in.Month(), in.Day()-offset, 0, 0, 0, 0, IST)
	return mon.Format("2006-01-02")
}

// ISTMonthStartString returns YYYY-MM-01 for the calendar month in IST containing t.
func ISTMonthStartString(t time.Time) string {
	in := t.In(IST)
	return time.Date(in.Year(), in.Month(), 1, 0, 0, 0, 0, IST).Format("2006-01-02")
}

// DailyShowDate returns the First Day First Show date string (resets 06:00 IST).
func DailyShowDate(t time.Time) string {
	shifted := t.In(IST).Add(-6 * time.Hour)
	return shifted.Format("2006-01-02")
}

// DailyShowNextReset returns the next 06:00 IST timestamp after t.
func DailyShowNextReset(t time.Time) time.Time {
	in := t.In(IST)
	reset := time.Date(in.Year(), in.Month(), in.Day(), 6, 0, 0, 0, IST)
	if !in.Before(reset) {
		reset = reset.AddDate(0, 0, 1)
	}
	return reset.UTC()
}