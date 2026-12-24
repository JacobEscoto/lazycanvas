package cmd

import (
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Watch, check, and modify the current configuration",
}

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Check the current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgExists, err := config.HasConfig()
		if err != nil {
			return err
		}
		if !cfgExists {
			return errors.New("there is no configuration file. Use config init to start from scratch")
		}
		_, loadErr := config.Load()
		if loadErr != nil {
			return loadErr
		}
		fmt.Println("Verification complete. Configuration is valid.")
		return nil
	},
}

type InitParams struct {
	force         bool
	configuration config.Config
}

var initParams = &InitParams{}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "create a configuration file from scratch",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgExists, err := config.HasConfig()
		if err != nil {
			return err
		}
		if !initParams.force && cfgExists {
			return errors.New("there is an existing configuration file")
		}
		saveErr := initParams.configuration.Save()
		if saveErr != nil {
			return fmt.Errorf("failed to save configuration: %w", saveErr)
		}
		return nil
	},
}

func init() {
	initCmd.Flags().StringVar(&initParams.configuration.Token, "token", "", "The access token from the Canvas LMS platform")
	initCmd.Flags().StringVar(&initParams.configuration.InstituteURL, "url", "", "The institute's URL custom domain")
	initCmd.Flags().BoolVarP(&initParams.force, "force", "f", false, "Change current configuration")

	if err := initCmd.MarkFlagRequired("token"); err != nil {
		panic(err)
	}
	if err := initCmd.MarkFlagRequired("url"); err != nil {
		panic(err)
	}

	configCmd.AddCommand(initCmd)
	configCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(configCmd)
}
