package cli

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// importConfig fills unset env-tagged fields without modifying the process environment.
func (cmd *Command) importConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	values, err := godotenv.Unmarshal(string(data))
	if err != nil {
		// A parser error can quote the contents of the file.
		return fmt.Errorf("invalid dotenv file %q", path)
	}
	for _, f := range cmd.fields {
		if f.configPath != nil || f.EnvVarName == "" || f.value.setCount > 0 {
			continue
		}
		if value, ok := values[f.EnvVarName]; ok {
			if err := f.value.Set(value); err != nil {
				// Setters can include the file value in their error message.
				return fmt.Errorf("invalid value for %s in %q", f.EnvVarName, path)
			}
		}
	}
	return nil
}
