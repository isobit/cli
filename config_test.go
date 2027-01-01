package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImportConfig(t *testing.T) {
	type Config struct {
		Port   int    `cli:"env=APP_PORT,required"`
		Name   string `cli:"env=APP_NAME"`
		Active bool   `cli:"env=APP_ACTIVE"`
		Config string `cli:"import_config,env=APP_FILE"`
	}

	t.Setenv("APP_NAME", "unchanged")
	path := filepath.Join(t.TempDir(), "settings.env")
	require.NoError(t, os.WriteFile(path, []byte("# settings\nAPP_PORT=3000\nAPP_NAME='a b'\nAPP_ACTIVE=true\n"), 0600))
	c := NewCLI()
	env := map[string]string{}
	c.LookupEnv = func(key string) (string, bool, error) {
		value, ok := env[key]
		return value, ok, nil
	}

	config := Config{Name: "default"}
	cmd, err := c.Build("test", &config)
	require.NoError(t, err)
	require.NoError(t, cmd.ParseArgs([]string{"--config", path}).Err)
	assert.Equal(t, Config{Port: 3000, Name: "a b", Active: true, Config: path}, config)

	assert.Equal(t, "unchanged", os.Getenv("APP_NAME"))

	env["APP_FILE"] = path
	env["APP_NAME"] = ""
	env["APP_PORT"] = "4000"
	config = Config{}
	require.NoError(t, c.New("test", &config).ParseArgs(nil).Err)
	assert.Equal(t, Config{Port: 4000, Active: true, Config: path}, config)

	config = Config{Name: "default"}
	require.NoError(t, c.New("test", &config).ParseArgs([]string{"--port=5000", "--active=false"}).Err)
	assert.Equal(t, Config{Port: 5000, Name: "", Config: path}, config)
}

func TestImportConfigErrors(t *testing.T) {
	_, err := Build("test", &struct {
		Path int `cli:"import_config"`
	}{})
	require.ErrorContains(t, err, "string")

	_, err = Build("test", &struct {
		Args []string `cli:"args,import_config"`
	}{})
	require.ErrorContains(t, err, "import_config")

	type Config struct {
		Path string        `cli:"import_config"`
		Port int           `cli:"env=CLI_TEST_PORT,required"`
		Wait time.Duration `cli:"env=CLI_TEST_WAIT"`
	}
	path := filepath.Join(t.TempDir(), "settings.env")
	c := NewCLI()
	c.LookupEnv = func(string) (string, bool, error) { return "", false, nil }
	parse := func(args ...string) error {
		return c.New("test", &Config{}).ParseArgs(args).Err
	}
	assert.ErrorContains(t, parse(), "required flag port")
	assert.ErrorIs(t, parse("--path", path, "--help"), ErrHelp)
	assert.ErrorIs(t, parse("--path", path), os.ErrNotExist)

	require.NoError(t, os.WriteFile(path, []byte("CLI_TEST_PORT=bad\n"), 0600))
	assert.ErrorContains(t, parse("--path", path), "CLI_TEST_PORT")
	require.NoError(t, parse("--path", path, "--port", "80"))

	require.NoError(t, os.WriteFile(path, []byte("CLI_TEST_PORT=80\nCLI_TEST_WAIT=sample-not-a-duration\n"), 0600))
	err = parse("--path", path)
	require.ErrorContains(t, err, "CLI_TEST_WAIT")
	assert.NotContains(t, err.Error(), "sample-not-a-duration")

	require.NoError(t, os.WriteFile(path, []byte("TOKEN='unterminated\n"), 0600))
	err = parse("--path", path)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "unterminated")
}
