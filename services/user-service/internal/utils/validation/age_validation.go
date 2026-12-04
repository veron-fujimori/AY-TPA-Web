package validation

import (
	"time"
)

func ValidateAge(dateOfBirth time.Time) bool {
	age := time.Now().Year() - dateOfBirth.Year()
	if time.Now().YearDay() < dateOfBirth.YearDay() {
		age--
	}
	return age >= 13
}
