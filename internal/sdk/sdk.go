package sdk

import (
	"boilerroom/internal/config"
	"boilerroom/internal/project"
	"fmt"
	"os"
	"path/filepath"
)

func CheckExists(project project.Project) error {
	basePath := filepath.Join(project.Config.Sdk.Path, "redistributable_bin")

	requiredFiles := []string{
		"steam_api.dll",
		filepath.Join("win64", "steam_api64.dll"),
		filepath.Join("osx", "libsteam_api.dylib"),
		filepath.Join("linux32", "libsteam_api.so"),
		filepath.Join("linux64", "libsteam_api.so"),
	}

	for _, file := range requiredFiles {
		fullPath := filepath.Join(basePath, file)
		if _, err := os.Stat(fullPath); err != nil {
			return fmt.Errorf("steam sdk binary not found at '%s': %w", fullPath, err)
		}
	}

	return nil
}

func CopyToDepot(project project.Project, depot config.Depot) error {
	if !depot.IncludeSdk {
		return nil // do not include the sdk in the depot
	}

	binaryPath := depot.SdkPlatform.GetBinaryPath()
	binaryName := filepath.Base(binaryPath)
	fullBinaryPath := filepath.Join(project.Config.Sdk.Path, "redistributable_bin", binaryPath)

	destPath := filepath.Join(project.GetDepotSdkDestinationPath(depot), binaryName)
	destDir := filepath.Dir(destPath)

	// Create the destination directory if it doesn't exist
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory for sdk '%s': %w", err)
	}

	// Copy the file
	source, err := os.ReadFile(fullBinaryPath)
	if err != nil {
		return fmt.Errorf("failed to read sdk binary from '%s': %w", fullBinaryPath, err)
	}

	if err := os.WriteFile(destPath, source, 0644); err != nil {
		return fmt.Errorf("failed to write sdk binary to '%s': %w", destPath, err)
	}

	return nil
}
