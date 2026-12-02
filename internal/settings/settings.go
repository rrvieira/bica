// Package settings holds what Bica is set up with on its web page: how long
// digests are kept. They are saved in the database, and can change while
// Bica runs.
package settings

import (
	"fmt"

	"github.com/rrvieira/bica/internal/problems"
)

// Settings are the settings as saved and edited. They are stored as JSON:
// their field names must not change.
type Settings struct {
	// RetentionDays is how many days of digests are kept, today's
	// included, with their images and videos: 0 keeps them all.
	RetentionDays int `json:"retentionDays"`
}

// MaxRetentionDays bounds Settings.RetentionDays, at ten years.
const MaxRetentionDays = 3650

// Defaults returns the settings Bica starts with.
func Defaults() Settings {
	return Settings{RetentionDays: 90}
}

// Check returns problems.Problems telling what is invalid in s, or nil.
func (s Settings) Check() error {
	p := problems.Problems{}
	if d := s.RetentionDays; d < 0 || d > MaxRetentionDays {
		p.Add("retentionDays", fmt.Sprintf("Enter from 0, to keep every day, to %d days", MaxRetentionDays))
	}
	return p.Err()
}
