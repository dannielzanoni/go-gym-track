package repositories

import (
	"context"
	"fmt"
	"time"

	"go-gym-track/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ActivityContributionRepository struct {
	db *pgxpool.Pool
}

type activityContributionAggregate struct {
	date         string
	workoutCount int
	cardioCount  int
	cardioTypes  []string
}

func NewActivityContributionRepository(db *pgxpool.Pool) *ActivityContributionRepository {
	return &ActivityContributionRepository{db: db}
}

func (r *ActivityContributionRepository) Summary(
	ctx context.Context,
	userID string,
	from, to time.Time,
	timezone string,
) (models.ActivityContributionResponse, error) {
	rows, err := r.db.Query(ctx, `
		WITH activity_events AS (
			SELECT completed_at AS occurred_at,
			       1::integer AS workout_count,
			       0::integer AS cardio_count,
			       NULL::text AS cardio_type
			FROM public.workout_sessions
			WHERE user_id = $1 AND status = 'completed'
			  AND completed_at >= $2 AND completed_at < $3

			UNION ALL

			SELECT occurred_at,
			       0::integer AS workout_count,
			       1::integer AS cardio_count,
			       activity_type AS cardio_type
			FROM public.cardio_records
			WHERE user_id = $1
			  AND occurred_at >= $2 AND occurred_at < $3
		)
		SELECT to_char(occurred_at AT TIME ZONE $4, 'YYYY-MM-DD') AS local_date,
		       sum(workout_count)::integer,
		       sum(cardio_count)::integer,
		       COALESCE(
			       array_agg(DISTINCT cardio_type ORDER BY cardio_type)
			       FILTER (WHERE cardio_type IS NOT NULL),
			       '{}'::text[]
		       )
		FROM activity_events
		GROUP BY local_date
		ORDER BY local_date
	`, userID, from, to.AddDate(0, 0, 1), timezone)
	if err != nil {
		return models.ActivityContributionResponse{}, fmt.Errorf("query activity contributions: %w", err)
	}
	defer rows.Close()

	aggregates := make([]activityContributionAggregate, 0)
	for rows.Next() {
		var aggregate activityContributionAggregate
		if err := rows.Scan(
			&aggregate.date,
			&aggregate.workoutCount,
			&aggregate.cardioCount,
			&aggregate.cardioTypes,
		); err != nil {
			return models.ActivityContributionResponse{}, fmt.Errorf("scan activity contributions: %w", err)
		}
		aggregates = append(aggregates, aggregate)
	}
	if err := rows.Err(); err != nil {
		return models.ActivityContributionResponse{}, fmt.Errorf("iterate activity contributions: %w", err)
	}

	return buildActivityContributionResponse(from, to, aggregates), nil
}

func buildActivityContributionResponse(
	from, to time.Time,
	aggregates []activityContributionAggregate,
) models.ActivityContributionResponse {
	response := models.ActivityContributionResponse{
		From: from.Format("2006-01-02"),
		To:   to.Format("2006-01-02"),
		Days: make([]models.ActivityContributionDay, 0, len(aggregates)),
	}
	for _, aggregate := range aggregates {
		activityCount := aggregate.workoutCount + aggregate.cardioCount
		if activityCount == 0 {
			continue
		}
		cardioTypes := aggregate.cardioTypes
		if cardioTypes == nil {
			cardioTypes = []string{}
		}
		response.Days = append(response.Days, models.ActivityContributionDay{
			Date:           aggregate.date,
			ActivityCount:  activityCount,
			WorkoutCount:   aggregate.workoutCount,
			CardioCount:    aggregate.cardioCount,
			HasWorkout:     aggregate.workoutCount > 0,
			HasCardio:      aggregate.cardioCount > 0,
			CardioTypes:    cardioTypes,
			IntensityLevel: activityContributionIntensityLevel(activityCount),
		})
		response.TotalActivities += activityCount
	}
	response.TotalActiveDays = len(response.Days)
	return response
}

// activityContributionIntensityLevel intentionally measures recorded activity
// volume, not physical effort. Keeping it isolated makes the heuristic easy to
// replace without changing the endpoint contract.
func activityContributionIntensityLevel(activityCount int) int {
	if activityCount <= 0 {
		return 0
	}
	return min(activityCount, 4)
}
