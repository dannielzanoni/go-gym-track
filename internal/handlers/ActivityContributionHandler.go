package handlers

import (
	"fmt"
	"net/http"
	"time"

	"go-gym-track/internal/apperror"
	"go-gym-track/internal/middleware"
	"go-gym-track/internal/repositories"

	"github.com/gin-gonic/gin"
)

const maximumActivityContributionDays = 366

type ActivityContributionHandler struct {
	repository *repositories.ActivityContributionRepository
}

func NewActivityContributionHandler(repository *repositories.ActivityContributionRepository) *ActivityContributionHandler {
	return &ActivityContributionHandler{repository: repository}
}

func (h *ActivityContributionHandler) Get(c *gin.Context) {
	timezone := c.DefaultQuery("timezone", "America/Sao_Paulo")
	if len(timezone) > 64 {
		respondError(c, apperror.ErrValidation)
		return
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		respondError(c, apperror.ErrValidation)
		return
	}

	from, to, err := activityContributionPeriod(
		time.Now(),
		c.Query("from"),
		c.Query("to"),
		location,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	response, err := h.repository.Summary(
		c.Request.Context(),
		middleware.UserID(c),
		from,
		to,
		timezone,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	respondData(c, http.StatusOK, response)
}

func activityContributionPeriod(now time.Time, fromValue, toValue string, location *time.Location) (time.Time, time.Time, error) {
	today := now.In(location)
	to := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)
	var err error
	if toValue != "" {
		to, err = time.ParseInLocation("2006-01-02", toValue, location)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: to must use YYYY-MM-DD", apperror.ErrValidation)
		}
	}

	from := to.AddDate(0, 0, -364)
	if fromValue != "" {
		from, err = time.ParseInLocation("2006-01-02", fromValue, location)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: from must use YYYY-MM-DD", apperror.ErrValidation)
		}
	}
	if from.After(to) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: from must not be after to", apperror.ErrValidation)
	}
	if activityContributionDayCount(from, to) > maximumActivityContributionDays {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: date range cannot exceed %d days", apperror.ErrValidation, maximumActivityContributionDays)
	}
	return from, to, nil
}

func activityContributionDayCount(from, to time.Time) int {
	fromUTC := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	toUTC := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(toUTC.Sub(fromUTC)/(24*time.Hour)) + 1
}
