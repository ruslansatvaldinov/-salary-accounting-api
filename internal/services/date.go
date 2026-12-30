package services

import (
	"errors"
	"time"
)

func parseDate(value, field string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, errors.New("invalid " + field + " format (use yyyy-mm-dd)")
	}
	return parsed, nil
}
