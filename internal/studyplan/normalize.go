package studyplan

import (
	"fmt"
	"strings"
)

// NormalizeProfile applies defaults and produces an LLM-friendly payload.
func NormalizeProfile(profile Profile, defaults Defaults) NormalizedProfile {
	return NormalizedProfile{
		Age:         normalizeAge(profile.Age, defaults.UnknownValue),
		Gender:      normalizeString(profile.Gender, defaults.UnknownValue),
		Language:    normalizeString(profile.Language, defaults.Language),
		Duration:    normalizeString(profile.Duration, defaults.Duration),
		ProfileText: normalizeString(profile.ProfileText, ""),
	}
}

func normalizeAge(age *int, fallback string) string {
	if age == nil || *age <= 0 {
		return fallback
	}
	return fmt.Sprintf("%d", *age)
}

func normalizeString(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}
