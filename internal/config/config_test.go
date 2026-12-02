package config

import (
	"log/slog"
	"testing"
)

func TestLoad(t *testing.T) {
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	c, err := Load(getenv)
	if err != nil || c.DatabasePath != "bica.db" || c.MediaPath != "media" || c.LogLevel != slog.LevelInfo {
		t.Errorf("defaults = %+v, %v", c, err)
	}
	env["DATABASE_PATH"], env["MEDIA_PATH"], env["LOG_LEVEL"] = "/data/bica.db", "/data/media", "debug"
	if c, err := Load(getenv); err != nil || c.DatabasePath != "/data/bica.db" || c.MediaPath != "/data/media" || c.LogLevel != slog.LevelDebug {
		t.Errorf("config = %+v, %v", c, err)
	}
	env["LOG_LEVEL"] = "loud"
	if _, err := Load(getenv); err == nil {
		t.Error("an invalid level was taken")
	}
}
