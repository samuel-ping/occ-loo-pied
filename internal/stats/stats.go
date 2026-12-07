// Package stats compiles the occupancy records into the aggregates shown on the
// stats page. It is deliberately independent from storage so the calculations
// can be tested with plain table-driven tests.
package stats

import (
	"sort"
	"time"
	_ "time/tzdata"
)

const (
	Range7Days  = "7d"
	Range30Days = "30d"
	Range90Days = "90d"
	RangeAll    = "all"

	twoHours = 2 * time.Hour
)

// Visit is the subset of a stored metric needed for the stats calculations.
type Visit struct {
	Start    time.Time
	Duration *time.Duration
}

type Bucket struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type Habit struct {
	CurrentStreakDays int     `json:"currentStreakDays"`
	LongestStreakDays int     `json:"longestStreakDays"`
	LongestGapDays    int     `json:"longestGapDays"`
	AverageGapDays    float64 `json:"averageGapDays"`
	Visits            int     `json:"visits"`
	Days              int     `json:"days"`
	PerDay            float64 `json:"perDay"`
	FirstVisit        string  `json:"firstVisit,omitempty"`
}

type Heatmap struct {
	Start  string  `json:"start"`
	End    string  `json:"end"`
	Visits int     `json:"visits"`
	PerDay float64 `json:"perDay"`
	Counts []int   `json:"counts"`
}

type Result struct {
	TimeZone    string `json:"timeZone"`
	GeneratedAt string `json:"generatedAt"`
	Range       string `json:"range"`
	RangeStart  string `json:"rangeStart"`
	RangeEnd    string `json:"rangeEnd"`

	Visits          int     `json:"visits"`
	TimedVisits     int     `json:"timedVisits"`
	WithoutDuration int     `json:"withoutDuration"`
	OverTwoHours    int     `json:"overTwoHours"`
	PerDay          float64 `json:"perDay"`

	TotalSeconds    float64 `json:"totalSeconds"`
	AverageSeconds  float64 `json:"averageSeconds"`
	MedianSeconds   float64 `json:"medianSeconds"`
	LongestSeconds  float64 `json:"longestSeconds"`
	LongestStart    string  `json:"longestStart,omitempty"`
	ShortestSeconds float64 `json:"shortestSeconds"`
	ShortestStart   string  `json:"shortestStart,omitempty"`

	DurationBuckets []Bucket `json:"durationBuckets"`

	ByHour           []int   `json:"byHour"`
	ByWeekday        []int   `json:"byWeekday"`
	PeakHour         int     `json:"peakHour"`
	PeakHourCount    int     `json:"peakHourCount"`
	PeakWeekday      int     `json:"peakWeekday"`
	PeakWeekdayCount int     `json:"peakWeekdayCount"`
	WeekdayPerDay    float64 `json:"weekdayPerDay"`
	WeekendPerDay    float64 `json:"weekendPerDay"`

	Habit   Habit   `json:"habit"`
	Heatmap Heatmap `json:"heatmap"`
}

// NormalizeRange returns a supported range key. An empty or unknown value is
// treated as "all", which matches the API default.
func NormalizeRange(value string) string {
	switch value {
	case Range7Days, Range30Days, Range90Days, RangeAll:
		return value
	default:
		return RangeAll
	}
}

// Compute compiles visits into the stats payload for the requested range. The
// range applies to every aggregate, including streaks and the heatmap, so the
// whole response reflects the selected window.
func Compute(visits []Visit, now time.Time, loc *time.Location, rangeKey string) Result {
	if loc == nil {
		loc = time.UTC
	}

	rangeKey = NormalizeRange(rangeKey)

	clean := make([]Visit, 0, len(visits))
	for _, visit := range visits {
		if visit.Start.IsZero() {
			continue
		}
		clean = append(clean, visit)
	}
	sort.SliceStable(clean, func(i, j int) bool {
		return clean[i].Start.Before(clean[j].Start)
	})

	today := dayStart(now, loc)
	rangeStart := rangeStartFor(clean, today, loc, rangeKey)
	rangeEnd := today
	rangeDays := daysInclusive(rangeStart, rangeEnd)
	if rangeDays < 1 {
		rangeDays = 1
	}

	result := Result{
		TimeZone:        loc.String(),
		GeneratedAt:     now.Format(time.RFC3339),
		Range:           rangeKey,
		RangeStart:      formatDay(rangeStart),
		RangeEnd:        formatDay(rangeEnd),
		ByHour:          make([]int, 24),
		ByWeekday:       make([]int, 7),
		DurationBuckets: buildBuckets(),
	}

	var rangeVisits []Visit
	for _, visit := range clean {
		start := dayStart(visit.Start, loc)
		if start.Before(rangeStart) || start.After(rangeEnd) {
			continue
		}
		rangeVisits = append(rangeVisits, visit)

		local := visit.Start.In(loc)
		result.ByHour[local.Hour()]++
		result.ByWeekday[int(local.Weekday())]++
	}

	result.Visits = len(rangeVisits)
	result.PerDay = float64(result.Visits) / float64(rangeDays)
	result.PeakHour, result.PeakHourCount = peak(result.ByHour)
	result.PeakWeekday, result.PeakWeekdayCount = peak(result.ByWeekday)
	result.WeekdayPerDay, result.WeekendPerDay = weekdayAverages(result.ByWeekday, rangeStart, rangeEnd)

	compileDurations(&result, rangeVisits, loc)
	result.Habit = compileHabit(rangeVisits, today, rangeStart, rangeEnd, loc)
	result.Heatmap = compileHeatmap(rangeVisits, rangeStart, rangeEnd, loc)

	return result
}

func rangeStartFor(visits []Visit, today time.Time, loc *time.Location, rangeKey string) time.Time {
	switch rangeKey {
	case Range7Days:
		return today.AddDate(0, 0, -6)
	case Range30Days:
		return today.AddDate(0, 0, -29)
	case Range90Days:
		return today.AddDate(0, 0, -89)
	default:
		if len(visits) == 0 {
			return today
		}
		first := dayStart(visits[0].Start, loc)
		if first.After(today) {
			return today
		}
		return first
	}
}

func buildBuckets() []Bucket {
	return []Bucket{
		{Label: "0–1m"},
		{Label: "1–2m"},
		{Label: "2–5m"},
		{Label: "5–10m"},
		{Label: "10–20m"},
		{Label: "20–40m"},
		{Label: "40m+"},
	}
}

func compileDurations(result *Result, visits []Visit, loc *time.Location) {
	timed := make([]time.Duration, 0, len(visits))
	var total time.Duration
	var longest, shortest time.Duration
	haveLongest := false

	for _, visit := range visits {
		if visit.Duration == nil {
			continue
		}

		duration := *visit.Duration
		if duration < 0 {
			duration = 0
		}

		timed = append(timed, duration)
		total += duration
		result.DurationBuckets[bucketIndex(duration)].Count++

		if duration > twoHours {
			result.OverTwoHours++
		}

		if !haveLongest || duration > longest {
			longest = duration
			result.LongestSeconds = duration.Seconds()
			result.LongestStart = formatDay(visit.Start.In(loc))
		}
		if !haveLongest || duration < shortest {
			shortest = duration
			result.ShortestSeconds = duration.Seconds()
			result.ShortestStart = formatDay(visit.Start.In(loc))
		}
		haveLongest = true
	}

	result.TimedVisits = len(timed)
	result.WithoutDuration = result.Visits - result.TimedVisits
	result.TotalSeconds = total.Seconds()
	if len(timed) == 0 {
		return
	}

	result.AverageSeconds = result.TotalSeconds / float64(len(timed))
	sort.Slice(timed, func(i, j int) bool { return timed[i] < timed[j] })
	middle := len(timed) / 2
	if len(timed)%2 == 0 {
		result.MedianSeconds = (timed[middle-1].Seconds() + timed[middle].Seconds()) / 2
	} else {
		result.MedianSeconds = timed[middle].Seconds()
	}
}

func bucketIndex(duration time.Duration) int {
	switch {
	case duration < time.Minute:
		return 0
	case duration < 2*time.Minute:
		return 1
	case duration < 5*time.Minute:
		return 2
	case duration < 10*time.Minute:
		return 3
	case duration < 20*time.Minute:
		return 4
	case duration < 40*time.Minute:
		return 5
	default:
		return 6
	}
}

func weekdayAverages(byWeekday []int, start, end time.Time) (float64, float64) {
	weekdayVisits := 0
	for i := 1; i <= 5; i++ {
		weekdayVisits += byWeekday[i]
	}
	weekendVisits := byWeekday[0] + byWeekday[6]

	weekdays, weekends := 0, 0
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			weekends++
		} else {
			weekdays++
		}
	}

	var weekdayPerDay, weekendPerDay float64
	if weekdays > 0 {
		weekdayPerDay = float64(weekdayVisits) / float64(weekdays)
	}
	if weekends > 0 {
		weekendPerDay = float64(weekendVisits) / float64(weekends)
	}
	return weekdayPerDay, weekendPerDay
}

func compileHabit(visits []Visit, today, rangeStart, rangeEnd time.Time, loc *time.Location) Habit {
	habit := Habit{
		Visits: len(visits),
		Days:   daysInclusive(rangeStart, rangeEnd),
	}
	if habit.Days < 1 {
		habit.Days = 1
	}
	if len(visits) == 0 {
		return habit
	}

	daySet := make(map[string]time.Time)
	for _, visit := range visits {
		day := dayStart(visit.Start, loc)
		daySet[formatDay(day)] = day
	}

	days := make([]time.Time, 0, len(daySet))
	for _, day := range daySet {
		days = append(days, day)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })

	first := days[0]
	habit.FirstVisit = formatDay(first)
	habit.PerDay = float64(len(visits)) / float64(habit.Days)

	longestStreak := 1
	currentRun := 1
	longestGap := 0
	gapTotal := 0
	gapCount := 0

	for i := 1; i < len(days); i++ {
		gap := daysInclusive(days[i-1], days[i]) - 2
		if gap == 0 {
			currentRun++
			if currentRun > longestStreak {
				longestStreak = currentRun
			}
			continue
		}

		currentRun = 1
		gapTotal += gap
		gapCount++
		if gap > longestGap {
			longestGap = gap
		}
	}

	habit.LongestStreakDays = longestStreak
	habit.LongestGapDays = longestGap
	if gapCount > 0 {
		habit.AverageGapDays = float64(gapTotal) / float64(gapCount)
	}

	last := days[len(days)-1]
	if !last.After(today) && daysInclusive(last, today) <= 2 {
		streak := 1
		for i := len(days) - 1; i > 0; i-- {
			if daysInclusive(days[i-1], days[i]) != 2 {
				break
			}
			streak++
		}
		habit.CurrentStreakDays = streak
	}

	return habit
}

func compileHeatmap(visits []Visit, rangeStart, rangeEnd time.Time, loc *time.Location) Heatmap {
	start := dayStart(rangeStart, loc)
	start = start.AddDate(0, 0, -int(start.Weekday()))

	end := dayStart(rangeEnd, loc)
	end = end.AddDate(0, 0, 6-int(end.Weekday()))

	days := daysInclusive(start, end)
	counts := make([]int, days)
	from := dayStart(rangeStart, loc)
	to := dayStart(rangeEnd, loc)

	for _, visit := range visits {
		day := dayStart(visit.Start, loc)
		if day.Before(from) || day.After(to) {
			continue
		}
		index := daysInclusive(start, day) - 1
		if index >= 0 && index < days {
			counts[index]++
		}
	}

	total := 0
	for _, count := range counts {
		total += count
	}

	rangeDays := daysInclusive(from, to)
	if rangeDays < 1 {
		rangeDays = 1
	}

	return Heatmap{
		Start:  formatDay(start),
		End:    formatDay(end),
		Visits: total,
		PerDay: float64(total) / float64(rangeDays),
		Counts: counts,
	}
}

func peak(values []int) (int, int) {
	peakIndex := 0
	for i, value := range values {
		if value > values[peakIndex] {
			peakIndex = i
		}
	}
	return peakIndex, values[peakIndex]
}

func dayStart(value time.Time, loc *time.Location) time.Time {
	year, month, day := value.In(loc).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, loc)
}

func formatDay(value time.Time) string {
	return value.Format("2006-01-02")
}

// daysInclusive counts calendar days between two local midnights without being
// affected by daylight saving transitions.
func daysInclusive(start, end time.Time) int {
	startYear, startMonth, startDay := start.Date()
	endYear, endMonth, endDay := end.Date()
	startUTC := time.Date(startYear, startMonth, startDay, 0, 0, 0, 0, time.UTC)
	endUTC := time.Date(endYear, endMonth, endDay, 0, 0, 0, 0, time.UTC)
	return int(endUTC.Sub(startUTC)/(24*time.Hour)) + 1
}
