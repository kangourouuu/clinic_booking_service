package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitConfigReturnsErrorWhenFileMissing(t *testing.T) {
	t.Setenv("CONFIG_DIR", filepath.Join(t.TempDir(), "missing.yaml"))
	assert.Error(t, InitConfig())
}

func TestInitConfigReadsMainSectionFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "main:\n  port: \"9123\"\n  database: true\n"
	assert.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	t.Setenv("CONFIG_DIR", path)

	assert.NoError(t, InitConfig())
	assert.Equal(t, "9123", AppConfig.Main.Port)
	assert.True(t, AppConfig.Main.DB)
}
