package cli

import (
	"boilerroom/internal/project"
	"boilerroom/internal/script"
	"boilerroom/internal/sdk"
	"boilerroom/internal/steamcmd"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func init() {
	buildCmd.Flags().StringVarP(&buildProjectFile, "project-file", "f", "boiler.yaml", "Path to project file to load")
}

var buildProjectFile string

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Run the build scripts to deploy depots",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !steamcmd.IsInstalled() {
			return fmt.Errorf("steamcmd not found in PATH - you need to install it first")
		}

		// handle the project directory
		projectDir := filepath.Dir(buildProjectFile)
		projectFileName := filepath.Base(buildProjectFile)
		baseDir := ""
		if projectDir == "." || projectDir == "" {
			// default to current directory
			wd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current working directory: %w", err)
			}
			baseDir = wd
		} else {
			baseDir = projectDir
		}

		if !project.Exists(baseDir, projectFileName) {
			return fmt.Errorf("project does not exist at '%s'", buildProjectFile)
		}

		fmt.Printf("Loading project '%s'...\n", buildProjectFile)
		loadedProject, err := project.LoadProject(baseDir, projectFileName)
		if err != nil {
			return fmt.Errorf("failed to load project: %w", err)
		}

		// Clean up depot content paths
		fmt.Println("Cleaning up depot content paths...")
		for _, depot := range loadedProject.Config.Depots {
			depotPath := loadedProject.GetDepotContentPath(depot)
			entries, err := os.ReadDir(depotPath)
			if err != nil {
				return fmt.Errorf("failed to read depot directory '%s': %w", depotPath, err)
			}
			for _, entry := range entries {
				path := filepath.Join(depotPath, entry.Name())
				err := os.RemoveAll(path)
				if err != nil {
					return fmt.Errorf("failed to remove '%s': %w", path, err)
				}
			}
		}

		for _, depot := range loadedProject.Config.Depots {
			if !depot.IncludeSdk {
				continue
			}
			fmt.Printf("Copying SDK to depot '%d (%s)'...\n", depot.ID, depot.Description)
			err := sdk.CopyToDepot(*loadedProject, depot)
			if err != nil {
				return fmt.Errorf("failed to copy SDK to depot '%d (%s)': %w", depot.ID, depot.Description, err)
			}
		}

		if loadedProject.Config.PreBuildCmd != "" {
			fmt.Println("Running pre-build script...")
			err := script.RunShell(loadedProject.Config.PreBuildCmd, loadedProject.GetContentPath())
			if err != nil {
				return fmt.Errorf("failed to run project pre-build script: %w", err)
			}
		}

		for _, depot := range loadedProject.Config.Depots {
			if depot.PreBuildCmd == "" {
				continue
			}

			fmt.Printf("Running pre-build script for depot '%d (%s)'...\n", depot.ID, depot.Description)
			err := script.RunShell(depot.PreBuildCmd, loadedProject.GetDepotContentPath(depot))
			if err != nil {
				return fmt.Errorf("failed to run pre-build script for depot '%d (%s)': %w", depot.ID, depot.Description, err)
			}
		}

		fmt.Println("Running steamcmd to build app...")
		err = steamcmd.AppBuild(*loadedProject)
		if err != nil {
			return fmt.Errorf("failed to build app with steamcmd: %w", err)
		}

		fmt.Println("Build complete!")

		return nil
	},
}
