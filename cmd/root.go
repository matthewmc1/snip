package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "snip",
	Short: "Weekly team snippet manager",
	Long:  `A TUI-based tool for managing weekly team snippets and generating newsletters.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.snip.yaml)")
	rootCmd.PersistentFlags().String("data-dir", "", "data directory (default is $HOME/.snip)")
	viper.BindPFlag("data_dir", rootCmd.PersistentFlags().Lookup("data-dir"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".snip")
	}

	viper.AutomaticEnv()
	viper.ReadInConfig()

	// Set defaults
	if viper.GetString("data_dir") == "" {
		home, _ := os.UserHomeDir()
		viper.Set("data_dir", home+"/.snip")
	}
}
