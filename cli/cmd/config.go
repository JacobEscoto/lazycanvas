// Package cmd defines the root and subcommands for LazyCanvas CLI.
package cmd

import (
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/config"
	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/spf13/cobra"
)

// configCmd groups subcommands for managing the local LazyCanvas configuration.
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Initialize and validate the local LazyCanvas configuration",
	Long: `Manage the local configuration file used by LazyCanvas to authenticate
against your Canvas LMS instance (stored with restricted file permissions).`,
}

// checkCmd verifies that the configuration file exists and can be loaded correctly.
var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate the current configuration file",
	Long:  `Verify that the local configuration file exists and contains valid settings without exposing the access token.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireConfig(); err != nil {
			return err
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), map[string]any{
				"valid":         true,
				"message":       "Configuration is valid.",
				"token_storage": cfg.TokenStorage,
			})
		}
		return printing.InfoMessage(
			cmd.OutOrStdout(),
			fmt.Sprintf("Verification complete. Configuration is valid (token storage: %s).", cfg.TokenStorage),
		)
	},
}

// initCmd creates a new configuration file or overwrites an existing one when --force is set.
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create or overwrite the local configuration file",
	Long: `Create a new local configuration file with your Canvas LMS instance URL
and access token. Use --force to overwrite an existing configuration.`,
	Example: `  lzc config init --url https://canvas.instructure.com --token <your-token>
lazycanvas config init --url https://canvas.instructure.com --token <new-token> --force`,
	RunE: func(cmd *cobra.Command, args []string) error {
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return err
		}
		token, err := cmd.Flags().GetString("token")
		if err != nil {
			return err
		}
		url, err := cmd.Flags().GetString("url")
		if err != nil {
			return err
		}

		exists, err := config.HasConfig()
		if err != nil {
			return err
		}
		if !force && exists {
			return errors.New("configuration file already exists; use --force to overwrite it")
		}
		cfg := config.Config{
			Token:        token,
			InstituteURL: url,
		}
		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}
		if exists && force {
			if err := printing.SuccessMessage(cmd.OutOrStdout(), "Configuration updated successfully"); err != nil {
				return err
			}
		} else {
			if err := printing.SuccessMessage(cmd.OutOrStdout(), "Configuration created successfully."); err != nil {
				return err
			}
		}
		return nil
	},
}

func init() {
	initCmd.Flags().String("token", "", "Canvas LMS personal access token")
	initCmd.Flags().String("url", "", "Base URL of your Canvas LMS instance")
	initCmd.Flags().BoolP("force", "f", false, "Overwrite the existing configuration file")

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
