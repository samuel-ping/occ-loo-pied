package stats

import (
	"math"
	"testing"
	"time"
)

func mustLocation(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	return loc
}

func mustTime(t *testing.T, loc *time.Location, value string) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation("2006-01-02 15:04", value, loc)
	if err != nil {
		t.Fatalf("parse time %q: %v", value, err)
	}
	return parsed
}

func seconds(value int64) *time.Duration {
	duration := time.Duration(value) * time.Second
	return &duration
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestComputeRanges(t *testing.T) {
	loc := mustLocation(t)
	now := mustTime(t, loc, "2026-12-06 14:32")

	visits := []Visit{
		{Start: mustTime(t, loc, "2026-11-06 12:00")},
		{Start: mustTime(t, loc, "2026-11-07 12:00")},
		{Start: mustTime(t, loc, "2026-11-30 12:00")},
		{Start: mustTime(t, loc, "2026-12-06 12:00")},
		{Start: mustTime(t, loc, "2026-12-07 12:00")},
	}

	tests := []struct {
		name       string
		rangeKey   string
		wantStart  string
		wantVisits int
		wantPerDay float64
	}{
		{name: "seven days", rangeKey: Range7Days, wantStart: "2026-11-30", wantVisits: 2, wantPerDay: 2.0 / 7.0},
		{name: "thirty days", rangeKey: Range30Days, wantStart: "2026-11-07", wantVisits: 3, wantPerDay: 3.0 / 30.0},
		{name: "ninety days", rangeKey: Range90Days, wantStart: "2026-09-08", wantVisits: 4, wantPerDay: 4.0 / 90.0},
		{name: "all time", rangeKey: RangeAll, wantStart: "2026-11-06", wantVisits: 4, wantPerDay: 4.0 / 31.0},
		{name: "unknown becomes all", rangeKey: "nope", wantStart: "2026-11-06", wantVisits: 4, wantPerDay: 4.0 / 31.0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Compute(visits, now, loc, test.rangeKey)
			if result.RangeStart != test.wantStart {
				t.Errorf("RangeStart = %q, want %q", result.RangeStart, test.wantStart)
			}
			if result.RangeEnd != "2026-12-06" {
				t.Errorf("RangeEnd = %q, want 2026-12-06", result.RangeEnd)
			}
			if result.Visits != test.wantVisits {
				t.Errorf("Visits = %d, want %d", result.Visits, test.wantVisits)
			}
			if !almostEqual(result.PerDay, test.wantPerDay) {
				t.Errorf("PerDay = %v, want %v", result.PerDay, test.wantPerDay)
			}
		})
	}
}

func TestComputeDurations(t *testing.T) {
	loc := mustLocation(t)
	now := mustTime(t, loc, "2026-12-06 14:32")

	visits := []Visit{
		{Start: mustTime(t, loc, "2026-12-01 08:00"), Duration: seconds(30)},
		{Start: mustTime(t, loc, "2026-12-02 08:00"), Duration: seconds(90)},
		{Start: mustTime(t, loc, "2026-12-03 08:00"), Duration: seconds(300)},
		{Start: mustTime(t, loc, "2026-12-04 08:00"), Duration: seconds(2*60*60 + 30*60)},
		{Start: mustTime(t, loc, "2026-12-05 08:00")},
	}

	result := Compute(visits, now, loc, RangeAll)

	if result.TimedVisits != 4 || result.WithoutDuration != 1 {
		t.Errorf("timed/without = %d/%d, want 4/1", result.TimedVisits, result.WithoutDuration)
	}
	if result.OverTwoHours != 1 {
		t.Errorf("OverTwoHours = %d, want 1", result.OverTwoHours)
	}
	if !almostEqual(result.TotalSeconds, 9420) {
		t.Errorf("TotalSeconds = %v, want 9420", result.TotalSeconds)
	}
	if !almostEqual(result.AverageSeconds, 2355) {
		t.Errorf("AverageSeconds = %v, want 2355", result.AverageSeconds)
	}
	if !almostEqual(result.MedianSeconds, 195) {
		t.Errorf("MedianSeconds = %v, want 195", result.MedianSeconds)
	}
	if !almostEqual(result.LongestSeconds, 9000) {
		t.Errorf("LongestSeconds = %v, want 9000", result.LongestSeconds)
	}
	if result.LongestStart != "2026-12-04" {
		t.Errorf("LongestStart = %q, want 2026-12-04", result.LongestStart)
	}
	if !almostEqual(result.ShortestSeconds, 30) {
		t.Errorf("ShortestSeconds = %v, want 30", result.ShortestSeconds)
	}
	if result.ShortestStart != "2026-12-01" {
		t.Errorf("ShortestStart = %q, want 2026-12-01", result.ShortestStart)
	}

	wantBuckets := []int{1, 1, 0, 1, 0, 0, 1}
	if len(result.DurationBuckets) != len(wantBuckets) {
		t.Fatalf("buckets len = %d, want %d", len(result.DurationBuckets), len(wantBuckets))
	}
	for i, count := range wantBuckets {
		if result.DurationBuckets[i].Count != count {
			t.Errorf("bucket %d (%s) = %d, want %d", i, result.DurationBuckets[i].Label, result.DurationBuckets[i].Count, count)
		}
	}
}

func TestComputeRhythm(t *testing.T) {
	loc := mustLocation(t)
	now := mustTime(t, loc, "2026-12-06 14:32")

	visits := []Visit{
		{Start: mustTime(t, loc, "2026-11-09 07:15")}, // Monday
		{Start: mustTime(t, loc, "2026-11-10 07:45")}, // Tuesday
		{Start: mustTime(t, loc, "2026-11-14 12:00")}, // Saturday
		{Start: mustTime(t, loc, "2026-12-05 12:30")}, // Saturday
		{Start: mustTime(t, loc, "2026-12-06 23:05")}, // Sunday
	}

	result := Compute(visits, now, loc, Range30Days)

	if result.ByHour[7] != 2 || result.ByHour[12] != 2 || result.ByHour[23] != 1 {
		t.Errorf("ByHour = %v, want 2 at 07, 2 at 12, 1 at 23", result.ByHour)
	}
	if result.PeakHour != 7 || result.PeakHourCount != 2 {
		t.Errorf("peak hour = %d (%d), want 7 (2)", result.PeakHour, result.PeakHourCount)
	}
	if result.ByWeekday[6] != 2 {
		t.Errorf("Saturday visits = %d, want 2", result.ByWeekday[6])
	}
	if result.PeakWeekday != 6 || result.PeakWeekdayCount != 2 {
		t.Errorf("peak weekday = %d (%d), want 6 (2)", result.PeakWeekday, result.PeakWeekdayCount)
	}
	if !almostEqual(result.WeekdayPerDay, 2.0/20.0) {
		t.Errorf("WeekdayPerDay = %v, want %v", result.WeekdayPerDay, 2.0/20.0)
	}
	if !almostEqual(result.WeekendPerDay, 3.0/10.0) {
		t.Errorf("WeekendPerDay = %v, want %v", result.WeekendPerDay, 3.0/10.0)
	}
}

func TestComputeHabit(t *testing.T) {
	loc := mustLocation(t)
	now := mustTime(t, loc, "2026-12-06 14:32")

	visits := []Visit{
		{Start: mustTime(t, loc, "2026-11-28 09:00")},
		{Start: mustTime(t, loc, "2026-11-30 09:00")},
		{Start: mustTime(t, loc, "2026-12-01 09:00")},
		{Start: mustTime(t, loc, "2026-12-02 09:00")},
		{Start: mustTime(t, loc, "2026-12-04 09:00")},
		{Start: mustTime(t, loc, "2026-12-05 09:00")},
		{Start: mustTime(t, loc, "2026-12-06 09:00")},
	}

	result := Compute(visits, now, loc, RangeAll)
	habit := result.Habit

	if habit.CurrentStreakDays != 3 {
		t.Errorf("CurrentStreakDays = %d, want 3", habit.CurrentStreakDays)
	}
	if habit.LongestStreakDays != 3 {
		t.Errorf("LongestStreakDays = %d, want 3", habit.LongestStreakDays)
	}
	if habit.LongestGapDays != 1 {
		t.Errorf("LongestGapDays = %d, want 1", habit.LongestGapDays)
	}
	if !almostEqual(habit.AverageGapDays, 1) {
		t.Errorf("AverageGapDays = %v, want 1", habit.AverageGapDays)
	}
	if habit.Visits != 7 {
		t.Errorf("Visits = %d, want 7", habit.Visits)
	}
	if habit.Days != 9 {
		t.Errorf("Days = %d, want 9", habit.Days)
	}
	if habit.FirstVisit != "2026-11-28" {
		t.Errorf("FirstVisit = %q, want 2026-11-28", habit.FirstVisit)
	}
	if !almostEqual(habit.PerDay, 7.0/9.0) {
		t.Errorf("PerDay = %v, want %v", habit.PerDay, 7.0/9.0)
	}
}

func TestComputeHeatmap(t *testing.T) {
	loc := mustLocation(t)
	now := mustTime(t, loc, "2026-12-06 14:32")

	visits := []Visit{
		{Start: mustTime(t, loc, "2025-12-14 09:00")},
		{Start: mustTime(t, loc, "2026-12-06 09:00")},
	}

	result := Compute(visits, now, loc, RangeAll)
	heatmap := result.Heatmap

	if heatmap.Start != "2025-12-14" {
		t.Errorf("Start = %q, want 2025-12-14", heatmap.Start)
	}
	if heatmap.End != "2026-12-12" {
		t.Errorf("End = %q, want 2026-12-12", heatmap.End)
	}
	if len(heatmap.Counts) != 364 {
		t.Fatalf("counts len = %d, want 364", len(heatmap.Counts))
	}
	if heatmap.Counts[0] != 1 {
		t.Errorf("counts[0] = %d, want 1", heatmap.Counts[0])
	}
	if heatmap.Counts[357] != 1 {
		t.Errorf("counts[357] = %d, want 1", heatmap.Counts[357])
	}
	if heatmap.Visits != 2 {
		t.Errorf("Visits = %d, want 2", heatmap.Visits)
	}
	if !almostEqual(heatmap.PerDay, 2.0/358.0) {
		t.Errorf("PerDay = %v, want %v", heatmap.PerDay, 2.0/358.0)
	}
}

func TestComputeRangeAppliesToHabitAndHeatmap(t *testing.T) {
	loc := mustLocation(t)
	now := mustTime(t, loc, "2026-12-06 14:32")

	visits := []Visit{
		{Start: mustTime(t, loc, "2026-11-06 12:00")},
		{Start: mustTime(t, loc, "2026-11-07 12:00")},
		{Start: mustTime(t, loc, "2026-11-30 12:00")},
		{Start: mustTime(t, loc, "2026-12-06 12:00")},
	}

	result := Compute(visits, now, loc, Range7Days)
	habit := result.Habit
	heatmap := result.Heatmap

	if habit.Visits != 2 || habit.Days != 7 {
		t.Errorf("habit visits/days = %d/%d, want 2/7", habit.Visits, habit.Days)
	}
	if !almostEqual(habit.PerDay, 2.0/7.0) {
		t.Errorf("habit PerDay = %v, want %v", habit.PerDay, 2.0/7.0)
	}
	if habit.CurrentStreakDays != 1 || habit.LongestStreakDays != 1 {
		t.Errorf("habit streaks = %d/%d, want 1/1", habit.CurrentStreakDays, habit.LongestStreakDays)
	}
	allTimeHabit := Compute(visits, now, loc, RangeAll).Habit
	if allTimeHabit.LongestStreakDays != 2 {
		t.Errorf("all-time LongestStreakDays = %d, want 2", allTimeHabit.LongestStreakDays)
	}
	if heatmap.Visits != 2 {
		t.Errorf("heatmap Visits = %d, want 2", heatmap.Visits)
	}
	if heatmap.Start != "2026-11-29" || heatmap.End != "2026-12-12" {
		t.Errorf("heatmap range = %s to %s, want 2026-11-29 to 2026-12-12", heatmap.Start, heatmap.End)
	}
	if len(heatmap.Counts) != 14 {
		t.Fatalf("heatmap counts len = %d, want 14", len(heatmap.Counts))
	}
	if !almostEqual(heatmap.PerDay, 2.0/7.0) {
		t.Errorf("heatmap PerDay = %v, want %v", heatmap.PerDay, 2.0/7.0)
	}
}

func TestComputeEmpty(t *testing.T) {
	loc := mustLocation(t)
	now := mustTime(t, loc, "2026-12-06 14:32")

	result := Compute(nil, now, loc, Range7Days)

	if result.Visits != 0 || result.TimedVisits != 0 || result.WithoutDuration != 0 {
		t.Errorf("visit counts = %d/%d/%d, want 0/0/0", result.Visits, result.TimedVisits, result.WithoutDuration)
	}
	if result.RangeStart != "2026-11-30" || result.RangeEnd != "2026-12-06" {
		t.Errorf("range = %s to %s, want 2026-11-30 to 2026-12-06", result.RangeStart, result.RangeEnd)
	}
	if len(result.DurationBuckets) != 7 {
		t.Errorf("buckets len = %d, want 7", len(result.DurationBuckets))
	}
	if len(result.ByHour) != 24 || len(result.ByWeekday) != 7 {
		t.Errorf("rhythm lens = %d/%d, want 24/7", len(result.ByHour), len(result.ByWeekday))
	}
	if result.Heatmap.Counts == nil || len(result.Heatmap.Counts) != 14 {
		t.Errorf("heatmap counts len = %d, want 14", len(result.Heatmap.Counts))
	}
	if result.Heatmap.Start != "2026-11-29" || result.Heatmap.End != "2026-12-12" {
		t.Errorf("heatmap range = %s to %s, want 2026-11-29 to 2026-12-12", result.Heatmap.Start, result.Heatmap.End)
	}
}
