package main

import (
	"fmt"

	"github.com/datapointchris/shadows/config"
	"github.com/spf13/cobra"
)

// configCmd groups the commands that answer questions about configuration.
//
// It has no RunE of its own, so 'shadows config' alone prints its help and
// lists the subcommands below it.
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show where Shadows reads its configuration",
}

// configPathCmd prints the path of the config file Shadows reads.
//
// It exists so the path is never written into help text or docs, because the
// path depends on XDG_CONFIG_HOME and the home directory of whoever runs it.
var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the path of the config file Shadows reads",
	// Example is printed under "Examples:" in 'shadows config path --help'.
	// Cobra prints the string as written, so the two-space indent and the
	// column the descriptions line up in are typed here by hand.
	Example: `  shadows config path                print the default config file's path
  shadows config path -c ./alt.toml  print that path, existing or not`,
	// cobra.NoArgs refuses any positional argument as a usage error.
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := configFilePath(cmd)
		if err != nil {
			return err
		}
		// cmd.OutOrStdout() is stdout unless a test swaps it out.
		_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
		return err
	},
}

// configFilePath returns the config file a command reads: the --config
// value when one was given, and the default path otherwise.
//
// Only a command that declares --config can call it. On any other command
// cmd.Flags().GetString returns an error, because the flag does not exist.
func configFilePath(cmd *cobra.Command) (string, error) {
	path, err := cmd.Flags().GetString("config")
	if err != nil {
		return "", err
	}
	if path != "" {
		return path, nil
	}
	defaultPath, err := config.GetDefaultConfigPath()
	if err != nil {
		// The default path fails only when neither XDG_CONFIG_HOME nor the
		// home directory can be found. --config skips both, so the error
		// names it as a third way out.
		return "", fmt.Errorf("%w, or pass --config <file>", err)
	}
	return defaultPath, nil
}

func init() {
	// --config is declared here, on the one command that reads it, rather
	// than on rootCmd, where every command would inherit and advertise it.
	// Flags() holds the flags local to this command alone.
	configPathCmd.Flags().StringP("config", "c", "", "config file to read in place of the default")

	configCmd.AddCommand(configPathCmd)
	rootCmd.AddCommand(configCmd)
}
