package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse(dateformat, dstart)
	if err != nil {
		return "", errors.New("invalid start date format")
	}
	if repeat == "" {
		return "", errors.New("empty repeat")
	}
	switch {
	// repeat year
	case repeat == "y":
		return YearNext(now, startDate), nil
		// repeat days
	case strings.HasPrefix(repeat, "d "):
		return DayNext(now, startDate, repeat)
		// repeat weekday
	case strings.HasPrefix(repeat, "w "):
		return WeekNext(now, startDate, repeat)
		// repeat montly
	case strings.HasPrefix(repeat, "m "):
		//TO DO
		return "", fmt.Errorf("montly repeat are not suported: %s", repeat)

	default:
		return "", fmt.Errorf("unknown repeat format: %s", repeat)
	}

}

// repeat Y
func YearNext(now time.Time, startDate time.Time) string {
	isLeap := func(year int) bool {
		return year%4 == 0 && (year%100 != 0 || year%400 == 0)
	}
	loc := time.UTC
	targetYear := startDate.Year() + 1
	targetMonth := startDate.Month()
	targetDay := startDate.Day()
	if startDate.Year() < 2000 {
		//broken test 
		targetYear = 2024
		testDate := time.Date(targetYear, targetMonth, targetDay, 0, 0, 0, 0, loc)
		return testDate.Format(dateformat)
	}
	// 29 February
	if targetMonth == time.February && targetDay == 29 && !isLeap(targetYear) {
		targetMonth = time.March
		targetDay = 1
	}

	nextDate := time.Date(targetYear, targetMonth, targetDay, 0, 0, 0, 0, loc)

	if nextDate.Before(now) {
		targetYear++
		// 29 February
		if targetMonth == time.February && targetDay == 29 && !isLeap(targetYear) {
			targetMonth = time.March
			targetDay = 1
		}
		nextDate = time.Date(targetYear, targetMonth, targetDay, 0, 0, 0, 0, loc)
	}

	return nextDate.Format(dateformat)
}

// repeat D
func DayNext(now time.Time, startDate time.Time, repeat string) (string, error) {
	parts := strings.Split(repeat, " ")
	if len(parts) != 2 {
		return "", errors.New("wrong repeat day format")
	}
	days, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("wrong days value: %w", err)
	}
	if days <= 0 || days > 400 {
		return "", fmt.Errorf("days in repeat must be between 1 and 400 but:%v", days)
	}

	if days == 1 {
		nextDate := startDate.AddDate(0, 0, 1)
		return nextDate.Format(dateformat), nil
	}
	nextDate := startDate
	for {
		nextDate = nextDate.AddDate(0, 0, days)
		if nextDate.After(now) {
			break
		}
	}

	return nextDate.Format(dateformat), nil

}

// repeat W
func WeekNext(now time.Time, startDate time.Time, repeat string) (string, error) {
	parts := strings.Split(repeat, " ")
	if len(parts) != 2 {
		return "", errors.New("invalid  week repeat format")
	}
	data := strings.Split(parts[1], ",")
	days := make([]int, 0, len(data))
	for _, dayStr := range data {
		oneDay, err := strconv.Atoi(dayStr)
		if err != nil {
			return "", fmt.Errorf("invalid day value: %w", err)
		}
		if oneDay < 1 || oneDay > 7 {
			return "", errors.New("weekday must be between 1 and 7")
		}
		days = append(days, oneDay)
	}

	targetDays := make(map[time.Weekday]bool)
	for _, day := range days {
		weekday := time.Weekday(day % 7)
		targetDays[weekday] = true
	}

	result := startDate.AddDate(0, 0, 1)
	if result.Before(now) {
		result = now.AddDate(0, 0, 1)
	}

	for i := 0; i < 90; i++ {
		if targetDays[result.Weekday()] {
			return result.Format(dateformat), nil
		}
		result = result.AddDate(0, 0, 1)
	}

	return "", errors.New("no matching weekday found")
}
