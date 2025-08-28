package cli

import (
	"boilerroom/internal/project"
	"boilerroom/internal/steamcmd"
	"boilerroom/internal/templates"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func init() {
	initCmd.Flags().StringVarP(&initProjectFile, "project-file", "f", "boiler.yaml", "Path to project file to create")
}

var initProjectFile string

var initCmd = &cobra.Command{
	Use:   "init [dir]",
	Short: "Initialise steamcmd directories and scripts",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !steamcmd.IsInstalled() {
			return fmt.Errorf("steamcmd not found in PATH - you need to install it first")
		}

		// handle the directory we're creating the project in
		projectDir := filepath.Dir(initProjectFile)
		projectFileName := filepath.Base(initProjectFile)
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

		fmt.Printf("Initialising '%s' as steamcmd project...\n", baseDir)

		// create the base directory to make sure it exists
		err := os.MkdirAll(baseDir, 0755)
		if err != nil {
			return fmt.Errorf("failed to create directory %s: %w", baseDir, err)
		}

		// create the subdirectories we'll be using for builds and config
		requiredDirs := []string{"scripts", "content", "output"}
		for _, dir := range requiredDirs {
			dirPath := filepath.Join(baseDir, dir)
			if err := os.MkdirAll(dirPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", dir, err)
			}
		}

		// load project
		project, err := project.EnsureProject(baseDir, projectFileName)
		if err != nil {
			return fmt.Errorf("failed to load project: %w", err)
		}

		// create vdf scripts based on data in config
		err = templates.CreateVdfScripts(*project)
		if err != nil {
			return fmt.Errorf("failed to create vdf scripts: %w", err)
		}

		// create output path for project
		outputPath := project.GetOutputPath()
		if err := os.MkdirAll(outputPath, 0755); err != nil {
			return fmt.Errorf("failed to create output directory for project: %w", err)
		}

		// create content paths for depots
		for _, depot := range project.Config.Depots {
			contentPath := project.GetDepotContentPath(depot)
			if err := os.MkdirAll(contentPath, 0755); err != nil {
				return fmt.Errorf("failed to create content directory for depot: %w", err)
			}
		}

		return nil
	},
}
