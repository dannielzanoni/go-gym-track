package handlers

import (
	"errors"
	"testing"
	"time"

	"go-gym-track/internal/apperror"
)

func TestActivityContributionPeriod(t *testing.T) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.September, 2, 18, 0, 0, 0, location)

	tests := []struct {
		name     string
		from     string
		to       string
		wantFrom string
		wantTo   string
		wantErr  bool
	}{
		{name: "default 365 day period", wantFrom: "2025-09-03", wantTo: "2026-09-02"},
		{name: "explicit period", from: "2026-01-01", to: "2026-12-31", wantFrom: "2026-01-01", wantTo: "2026-12-31"},
		{name: "366 day leap period", from: "2024-01-01", to: "2024-12-31", wantFrom: "2024-01-01", wantTo: "2024-12-31"},
		{name: "from after to", from: "2026-02-01", to: "2026-01-01", wantErr: true},
		{name: "range too long", from: "2025-01-01", to: "2026-01-02", wantErr: true},
		{name: "invalid from", from: "01-01-2026", to: "2026-01-02", wantErr: true},
		{name: "invalid to", from: "2026-01-01", to: "tomorrow", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			from, to, err := activityContributionPeriod(now, test.from, test.to, location)
			if test.wantErr {
				if !errors.Is(err, apperror.ErrValidation) {
					t.Fatalf("error = %v, want validation error", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := from.Format("2006-01-02"); got != test.wantFrom {
				t.Errorf("from = %s, want %s", got, test.wantFrom)
			}
			if got := to.Format("2006-01-02"); got != test.wantTo {
				t.Errorf("to = %s, want %s", got, test.wantTo)
			}
		})
	}
}
