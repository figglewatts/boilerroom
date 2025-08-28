package steamcmd

import (
	"boilerroom/internal/project"
	"fmt"
	"path/filepath"
)

func AppBuild(project project.Project) error {
	appBuildScriptAbsolutePath, err := filepath.Abs(project.GetAppScriptPath())
	if err != nil {
		return fmt.Errorf("failed to get absolute path of app build script: %w", err)
	}

	args := []string{
		"+login", project.Config.Sdk.Username,
		"+run_app_build", appBuildScriptAbsolutePath,
		"+quit",
	}
	err = executeSteamCmd(args...)
	if err != nil {
		return fmt.Errorf("steamcmd failed to build app: %w", err)
	}

	return nil
}
