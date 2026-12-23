package main

import (
	"fmt"

	"github.com/datapointchris/goclikit"
	"github.com/datapointchris/shadows/config"
	"github.com/spf13/cobra"
)

// configCmd groups the commands that answer questions about configuration.
//
// goclikit.AsNamespace marks it as a command that only groups subcommands, and
// gives it a RunE. So 'shadows config' alone prints its help and lists the
// subcommands below it, and a word that names none of them, as in
// 'shadows config pth', is a usage error. Cobra alone would answer that word
// with the help screen and exit 0, which a script reads as success.
var configCmd = goclikit.AsNamespace(&cobra.Command{
	Use:   "config",
	Short: "Show where the config file belongs",
})

// configPathCmd prints the path where the config file belongs. It opens nothing,
// and no command reads the file yet, so the help text says so.
//
// It exists so the path is never written into help text or docs, because the
// path depends on XDG_CONFIG_HOME and the home directory of whoever runs it.
var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print where the config file belongs (no command reads it yet)",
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

// configFilePath returns the config file a command line names: the --config
// value when one was given, and the default path otherwise.
//
// Only a command that declares --config can call it. On any other command
// cmd.Flags().GetString returns an error, because the flag does not exist.
func configFilePath(cmd *cobra.Command) (string, error) {
	flagValue, err := cmd.Flags().GetString("config")
	if err != nil {
		return "", err
	}
	path, err := config.ResolveConfigPath(flagValue)
	if err != nil {
		// Only the default path can fail, when neither XDG_CONFIG_HOME nor
		// the home directory can be found. --config skips both, so the error
		// names it as a third way out.
		return "", fmt.Errorf("%w, or pass --config <file>", err)
	}
	return path, nil
}

func init() {
	// --config is declared here, on the one command that reads it, rather
	// than on rootCmd, where every command would inherit and advertise it.
	// Flags() holds the flags local to this command alone.
	configPathCmd.Flags().StringP("config", "c", "", "path to print in place of the default")

	configCmd.AddCommand(configPathCmd)
	rootCmd.AddCommand(configCmd)
}
