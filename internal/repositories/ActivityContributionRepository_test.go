package repositories

import (
	"reflect"
	"testing"
	"time"

	"go-gym-track/internal/models"
)

func TestBuildActivityContributionResponse(t *testing.T) {
	from := mustContributionDate(t, "2026-01-01")
	to := mustContributionDate(t, "2026-12-31")

	tests := []struct {
		name       string
		aggregates []activityContributionAggregate
		wantDays   []models.ActivityContributionDay
		wantTotal  int
	}{
		{
			name:       "user without activity",
			aggregates: nil,
			wantDays:   []models.ActivityContributionDay{},
		},
		{
			name: "only strength training",
			aggregates: []activityContributionAggregate{{
				date: "2026-01-03", workoutCount: 1,
			}},
			wantDays: []models.ActivityContributionDay{{
				Date: "2026-01-03", ActivityCount: 1, WorkoutCount: 1,
				HasWorkout: true, CardioTypes: []string{}, IntensityLevel: 1,
			}},
			wantTotal: 1,
		},
		{
			name: "only cardio",
			aggregates: []activityContributionAggregate{{
				date: "2026-02-04", cardioCount: 1, cardioTypes: []string{"bike"},
			}},
			wantDays: []models.ActivityContributionDay{{
				Date: "2026-02-04", ActivityCount: 1, CardioCount: 1,
				HasCardio: true, CardioTypes: []string{"bike"}, IntensityLevel: 1,
			}},
			wantTotal: 1,
		},
		{
			name: "strength training and cardio on the same day",
			aggregates: []activityContributionAggregate{{
				date: "2026-03-12", workoutCount: 1, cardioCount: 1, cardioTypes: []string{"treadmill"},
			}},
			wantDays: []models.ActivityContributionDay{{
				Date: "2026-03-12", ActivityCount: 2, WorkoutCount: 1, CardioCount: 1,
				HasWorkout: true, HasCardio: true, CardioTypes: []string{"treadmill"}, IntensityLevel: 2,
			}},
			wantTotal: 2,
		},
		{
			name: "multiple activities on the same day",
			aggregates: []activityContributionAggregate{{
				date: "2026-04-15", workoutCount: 2, cardioCount: 3, cardioTypes: []string{"bike", "football"},
			}},
			wantDays: []models.ActivityContributionDay{{
				Date: "2026-04-15", ActivityCount: 5, WorkoutCount: 2, CardioCount: 3,
				HasWorkout: true, HasCardio: true, CardioTypes: []string{"bike", "football"}, IntensityLevel: 4,
			}},
			wantTotal: 5,
		},
		{
			name: "period without activities ignores empty aggregates",
			aggregates: []activityContributionAggregate{{
				date: "2026-05-20", cardioTypes: nil,
			}},
			wantDays: []models.ActivityContributionDay{},
		},
		{
			name: "aggregates each date independently",
			aggregates: []activityContributionAggregate{
				{date: "2026-06-01", workoutCount: 1},
				{date: "2026-06-02", cardioCount: 2, cardioTypes: []string{"bike", "treadmill"}},
			},
			wantDays: []models.ActivityContributionDay{
				{Date: "2026-06-01", ActivityCount: 1, WorkoutCount: 1, HasWorkout: true, CardioTypes: []string{}, IntensityLevel: 1},
				{Date: "2026-06-02", ActivityCount: 2, CardioCount: 2, HasCardio: true, CardioTypes: []string{"bike", "treadmill"}, IntensityLevel: 2},
			},
			wantTotal: 3,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := buildActivityContributionResponse(from, to, test.aggregates)
			if got.From != "2026-01-01" || got.To != "2026-12-31" {
				t.Fatalf("period = %s..%s, want 2026-01-01..2026-12-31", got.From, got.To)
			}
			if got.TotalActiveDays != len(test.wantDays) {
				t.Fatalf("TotalActiveDays = %d, want %d", got.TotalActiveDays, len(test.wantDays))
			}
			if got.TotalActivities != test.wantTotal {
				t.Fatalf("TotalActivities = %d, want %d", got.TotalActivities, test.wantTotal)
			}
			if !reflect.DeepEqual(got.Days, test.wantDays) {
				t.Fatalf("Days = %#v, want %#v", got.Days, test.wantDays)
			}
		})
	}
}

func TestActivityContributionIntensityLevel(t *testing.T) {
	tests := []struct {
		activityCount int
		want          int
	}{
		{activityCount: -1, want: 0},
		{activityCount: 0, want: 0},
		{activityCount: 1, want: 1},
		{activityCount: 2, want: 2},
		{activityCount: 3, want: 3},
		{activityCount: 4, want: 4},
		{activityCount: 8, want: 4},
	}
	for _, test := range tests {
		if got := activityContributionIntensityLevel(test.activityCount); got != test.want {
			t.Errorf("activityContributionIntensityLevel(%d) = %d, want %d", test.activityCount, got, test.want)
		}
	}
}

func mustContributionDate(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
