package Untis

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

var Location *time.Location

func init() {
	godotenv.Load("../.env")
	timezone := os.Getenv("LOCATION_ENV")
	if timezone == "" {
		timezone = "UTC"
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		log.Printf("Failed to load timezone, set as UTC")
		loc = time.UTC
	}
	Location = loc
}

func GetTime() time.Time {
	return time.Now().In(Location)
}

// FridaySchoolEnd is the time after which Friday counts as over and the
// timetable for the following week is fetched instead of the current one.
const (
	FridaySchoolEndHour   = 16
	FridaySchoolEndMinute = 0
)

// GetTimetableWeek returns the Monday and Sunday of the school week that
// should currently be tracked. From Friday after school until Sunday evening,
// this is the following week.
func GetTimetableWeek(now time.Time) (time.Time, time.Time) {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekday := day.Weekday()

	// Days since Monday (Go: Sunday=0, Monday=1, ..., Saturday=6)
	daysSinceMonday := (int(weekday) + 6) % 7
	monday := day.AddDate(0, 0, -daysSinceMonday)

	pastFridaySchool := weekday == time.Friday &&
		(now.Hour() > FridaySchoolEndHour ||
			(now.Hour() == FridaySchoolEndHour && now.Minute() >= FridaySchoolEndMinute))

	if weekday == time.Saturday || weekday == time.Sunday || pastFridaySchool {
		monday = monday.AddDate(0, 0, 7)
	}

	sunday := monday.AddDate(0, 0, 6)
	return monday, sunday
}
