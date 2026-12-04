package validation

func ValidateGender(gender string) bool {
	return gender == "male" || gender == "female"
}
