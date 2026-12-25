package ops

// cold_after_days resolved (openspec add-cold-storage-tier): default 14,
// the file, the env over the file with 0 an effective value.

import (
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

func TestColdAfterDaysResolution(t *testing.T) {
	days := func(env map[string]string, file *config.WholeDays) (int, error) {
		e, err := RetentionFromEnv(func(k string) string { return env[k] })
		if err != nil {
			return 0, err
		}
		var dir *config.DirConfig
		if file != nil {
			dir = &config.DirConfig{Retention: &config.RetentionFile{ColdAfterDays: file}}
		}
		view, err := ResolveRetention(e, dir)
		return view.ColdAfterDays, err
	}
	thirty := config.WholeDays(30)
	const key = "TESTORAMA_RETENTION_COLD_AFTER_DAYS"
	for _, c := range []struct {
		env  map[string]string
		file *config.WholeDays
		want int
	}{
		{nil, nil, 14},
		{nil, &thirty, 30},
		{map[string]string{key: "0"}, &thirty, 0},
		{map[string]string{key: "7"}, nil, 7},
	} {
		if got, err := days(c.env, c.file); err != nil || got != c.want {
			t.Errorf("env %v file %v = %d, %v; want %d", c.env, c.file, got, err, c.want)
		}
	}
	for _, bad := range []string{"-1", "soon", "1.5"} {
		if _, err := days(map[string]string{key: bad}, nil); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
