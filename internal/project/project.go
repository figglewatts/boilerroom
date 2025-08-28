package project

import (
	"boilerroom/internal/config"
	"boilerroom/internal/sdk/platform"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/Iilun/survey/v2"
)

type Project struct {
	BasePath string
	FileName string
	Config   *config.Config
}

func (project Project) GetContentPath() string {
	// content path is ProjectPath/content/Name
	return path.Join(project.BasePath, "content", project.Config.Name)
}

func (project Project) GetContentPathRelativeTo(otherPath string) (string, error) {
	relPath, err := filepath.Rel(otherPath, project.GetContentPath())
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}

func (project Project) GetDepotContentPath(depot config.Depot) string {
	// depot content path is ProjectPath/content/Name/DepotID/
	return path.Join(project.GetContentPath(), fmt.Sprintf("%d", depot.ID))
}

func (project Project) GetDepotContentPathRelativeTo(otherPath string, depot config.Depot) (string, error) {
	relPath, err := filepath.Rel(otherPath, project.GetDepotContentPath(depot))
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}

func (project Project) GetOutputPath() string {
	// output path is ProjectPath/output/Name
	return path.Join(project.BasePath, "output", project.Config.Name)
}

func (project Project) GetOutputPathRelativeTo(otherPath string) (string, error) {
	relPath, err := filepath.Rel(otherPath, project.GetOutputPath())
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}

func (project Project) GetScriptsPath() string {
	// script path is ProjectPath/scripts/Name/
	return path.Join(project.BasePath, "scripts", project.Config.Name)
}

func (project Project) GetScriptsPathRelativeTo(otherPath string) (string, error) {
	relPath, err := filepath.Rel(otherPath, project.GetScriptsPath())
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}

func (project Project) GetAppScriptPath() string {
	// app script path is ProjectPath/scripts/Name/AppID.vdf
	return path.Join(project.GetScriptsPath(), fmt.Sprintf("%d.vdf", project.Config.AppID))
}

func (project Project) GetDepotScriptPath(depot config.Depot) string {
	// depot script path is ProjectPath/scripts/Name/DepotID.vdf
	return path.Join(project.GetScriptsPath(), fmt.Sprintf("%d.vdf", depot.ID))
}

func (project Project) GetDepotScriptPathRelativeTo(otherPath string, depot config.Depot) (string, error) {
	relPath, err := filepath.Rel(otherPath, project.GetDepotScriptPath(depot))
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}

func (project Project) GetDepotSdkDestinationPath(depot config.Depot) string {
	// depot sdk destination path is ProjectPath/content/Name/DepotID/SdkDestination
	return path.Join(project.GetDepotContentPath(depot), depot.SdkDestination)
}

func getProjectPath(projectBaseDir, projectFileName string) string {
	return filepath.Join(projectBaseDir, projectFileName)
}

func projectExists(projectBaseDir, projectFileName string) bool {
	_, err := os.Stat(getProjectPath(projectBaseDir, projectFileName))
	return !os.IsNotExist(err)
}

func Exists(projectBaseDir, projectFileName string) bool {
	return projectExists(projectBaseDir, projectFileName)
}

func EnsureProject(projectBaseDir string, projectFileName string) (*Project, error) {
	if projectExists(projectBaseDir, projectFileName) {
		return LoadProject(projectBaseDir, projectFileName)
	} else {
		return NewProject(projectBaseDir, projectFileName)
	}
}

func NewProject(projectBaseDir string, projectFileName string) (*Project, error) {
	if projectExists(projectBaseDir, projectFileName) {
		return nil, fmt.Errorf("project already exists at '%s'", projectBaseDir)
	}

	fmt.Println("Creating new project...")
	projectConfig, err := promptUserForProjectInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get project info: %w", err)
	}

	projectPath := getProjectPath(projectBaseDir, projectFileName)
	fmt.Printf("Saving project config to '%s'...\n", projectPath)
	if err = projectConfig.Save(projectPath); err != nil {
		return nil, fmt.Errorf("failed to save project config: %w", err)
	}

	return &Project{
		BasePath: projectBaseDir,
		FileName: projectFileName,
		Config:   projectConfig,
	}, nil
}

func LoadProject(projectBaseDir string, projectFileName string) (*Project, error) {
	if !projectExists(projectBaseDir, projectFileName) {
		return nil, fmt.Errorf("project does not exist at '%s'", projectBaseDir)
	}

	projectPath := getProjectPath(projectBaseDir, projectFileName)
	fmt.Printf("Loading project config from '%s'...\n", projectPath)
	projectConfig, err := config.Load(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load project config: %w", err)
	}

	return &Project{
		BasePath: projectBaseDir,
		FileName: projectFileName,
		Config:   projectConfig,
	}, nil
}

var newProjectQuestions = []*survey.Question{
	{
		Name: "name",
		Prompt: &survey.Input{
			Message: "Project name:",
		},
		Validate: survey.Required,
	},
	{
		Name: "app_id",
		Prompt: &survey.Input{
			Message: "App ID:",
		},
		Validate: survey.Required,
	},
	{
		Name: "sdk_path",
		Prompt: &survey.Input{
			Message: "Steam SDK path (absolute):",
		},
		Validate: survey.Required,
	},
	{
		Name: "steamcmd_user",
		Prompt: &survey.Input{
			Message: "Steam user:",
		},
		Validate: survey.Required,
	},
	{
		Name: "description",
		Prompt: &survey.Input{
			Message: "Description:",
		},
		Validate: survey.Required,
	},
	{
		Name: "branch",
		Prompt: &survey.Input{
			Message: "Branch (leave blank for default):",
		},
	},
}

var depotQuestions = []*survey.Question{
	{
		Name: "id",
		Prompt: &survey.Input{
			Message: "Depot ID:",
		},
		Validate: survey.Required,
	},
	{
		Name: "description",
		Prompt: &survey.Input{
			Message: "Description:",
		},
		Validate: survey.Required,
	},
	{
		Name: "include_sdk",
		Prompt: &survey.Confirm{
			Message: "Include SDK in this depot?",
			Default: false,
		},
	},
}

var depotSdkQuestions = []*survey.Question{
	{
		Name: "sdk_platform",
		Prompt: &survey.Select{
			Message: "SDK Platform:",
			Options: platform.Platforms(),
		},
		Validate: survey.Required,
	},
	{
		Name: "sdk_destination",
		Prompt: &survey.Input{
			Message: "SDK Destination path in depot:",
			Default: ".",
		},
		Validate: survey.Required,
	},
}

func promptUserForProjectInfo() (*config.Config, error) {
	initialAnswers := struct {
		AppID       int    `survey:"app_id"`
		Name        string `survey:"name"`
		SteamUser   string `survey:"steamcmd_user"`
		SdkPath     string `survey:"sdk_path"`
		Description string `survey:"description"`
		Branch      string `survey:"branch"`
	}{}

	if err := survey.Ask(newProjectQuestions, &initialAnswers); err != nil {
		return nil, fmt.Errorf("failed getting new project info: %w", err)
	}

	var depots []config.Depot
	for {
		add := false
		if err := survey.AskOne(&survey.Confirm{
			Message: "Add a depot?",
			Default: false,
		}, &add); err != nil {
			return nil, fmt.Errorf("failed adding new depot info: %w", err)
		}
		if !add {
			break
		}

		depotAnswers := struct {
			ID          int    `survey:"id"`
			Description string `survey:"description"`
			IncludeSdk  bool   `survey:"include_sdk"`
		}{}

		if err := survey.Ask(depotQuestions, &depotAnswers); err != nil {
			return nil, fmt.Errorf("failed getting new depot info: %w", err)
		}

		depot := config.Depot{
			ID:          depotAnswers.ID,
			Description: depotAnswers.Description,
			IncludeSdk:  depotAnswers.IncludeSdk,
		}

		// Only ask SDK questions if user wants to include SDK
		if depotAnswers.IncludeSdk {
			sdkAnswers := struct {
				SdkPlatform    string `survey:"sdk_platform"`
				SdkDestination string `survey:"sdk_destination"`
			}{}

			if err := survey.Ask(depotSdkQuestions, &sdkAnswers); err != nil {
				return nil, fmt.Errorf("failed getting depot SDK info: %w", err)
			}

			// Parse the platform string to Platform type
			sdkPlatform, err := platform.ParsePlatform(sdkAnswers.SdkPlatform)
			if err != nil {
				return nil, fmt.Errorf("invalid platform selected: %w", err)
			}

			depot.SdkPlatform = sdkPlatform
			depot.SdkDestination = sdkAnswers.SdkDestination
		}

		depots = append(depots, depot)
	}

	return &config.Config{
		AppID: initialAnswers.AppID,
		Name:  initialAnswers.Name,
		Sdk: config.SdkConfig{
			Path:     initialAnswers.SdkPath,
			Username: initialAnswers.SteamUser,
		},
		Description: initialAnswers.Description,
		Branch:      initialAnswers.Branch,
		Depots:      depots,
	}, nil
}
