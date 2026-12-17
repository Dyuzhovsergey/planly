package event

// MaxReminderMinutes is one year of elapsed time.
const MaxReminderMinutes = 365 * 24 * 60

// ValidReminderMinutes accepts zero (disabled) or a positive lead time.
func ValidReminderMinutes(minutes int) bool {
	return minutes >= 0 && minutes <= MaxReminderMinutes
}

func validateReminderMinutes(minutes int, fields map[string][]string) {
	if !ValidReminderMinutes(minutes) {
		fields["reminderMinutes"] = []string{"must be between 0 and 525600 minutes"}
	}
}
