/*
Copyright © 2025 SAIRAMKUMAR M <sairamkumar.m@outlook.cim>
*/
package cmd

import (
	"fmt"
	"genesys/internal/repository"

	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Initialise a genesys repository",
	Long: `Initialise a genesys repository,
If path is not specified, current current directory will be used.

Will fail under the following conditions
- path cannot be accessed
- path points to a file
- .genesys/ cannot be created due to permission error

Args:
  path	(optional, default=".") location to init repo

`,
	Args: cobra.RangeArgs(0, 1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var targetPath string
		if len(args) == 0 {
			targetPath = "."
		} else {
			targetPath = args[0]
		}
		status, err := repository.InitOrLoadRepo(targetPath)
		switch status {
		case 0:
			fmt.Println("GeneSyS repository initialised : ", targetPath)
		case 1:
			fmt.Println("Error during initialisation : ", targetPath)
		case 2:
			fmt.Println("GeneSyS repository already initialised : ", targetPath)
		case 3:
			fmt.Println("GeneSyS repository already initialised, migrations performed : ",targetPath)
		}
		return err
	},
}

func init() {
	// rootCmd.AddCommand(initCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// initCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// initCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
