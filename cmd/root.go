/*
GeneSyS Generic Sync System
Copyright (c) 2025 Sairamkumar M <sairamkumar.m@outlook.com>

This Program is free software; you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This Program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

IMPORTANT: This Program is also subject to the Additional Terms defined
in the TRADEMARK_AND_ATTRIBUTION_POLICY.md file included in this distribution,
specifically concerning the use of the names "GeneSyS" and "Generic Sync System",
misrepresentation, and required attribution.
*/
package cmd

import (
	// "fmt"
	"genesys/internal/helper"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "genesys",
	Short: "GeneSyS",
	Long: `GeneSyS is a lightweight, file-level sync tool that keeps two folders identical.
It works over QUIC for fast, stable transfers and uses a small .genesys di rectory to track file metadata.
Both sides run the same binary. One side acts as the **local** executor, the other as the **remote** server.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		helper.PrintBanner()
		if len(args)==0 {
			cmd.Help()
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(initCmd, remoteCmd)
	rootCmd.SilenceUsage = true
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.genesys.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}


