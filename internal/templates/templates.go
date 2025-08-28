package templates

import (
	"boilerroom/internal/config"
	"boilerroom/internal/project"
	"embed"
	"fmt"
	"os"
	"path"
	"text/template"
)

//go:embed *.tmpl
var templateFiles embed.FS

type AppBuildData struct {
	AppID       int
	Description string
	Preview     bool
	Branch      string
	ContentPath string
	OutputPath  string
	Depots      []DepotBuildData
}

type DepotBuildData struct {
	SourceDepot config.Depot
	ID          int
	ContentPath string
	ScriptPath  string
}

func CreateVdfScripts(project project.Project) error {
	data, err := createDataFromProject(project)
	if err != nil {
		return fmt.Errorf("failed to prepare data for script templating: %w", err)
	}

	appScriptPath := project.GetAppScriptPath()
	fmt.Printf("Creating app build script at '%s'...\n", appScriptPath)
	if err := createAppBuildFile(appScriptPath, *data); err != nil {
		return fmt.Errorf("failed to create app build script at '%s': %w", appScriptPath, err)
	}

	for _, depot := range data.Depots {
		depotScriptPath := project.GetDepotScriptPath(depot.SourceDepot)
		fmt.Printf("Creating depot build script at '%s'...\n", depotScriptPath)
		if err := createDepotBuildFile(depotScriptPath, depot); err != nil {
			return fmt.Errorf("failed to create depot build script at '%s': %w", depotScriptPath, err)
		}
	}

	return nil
}

func createDataFromProject(project project.Project) (*AppBuildData, error) {
	contentPath, err := project.GetContentPathRelativeTo(project.GetScriptsPath())
	if err != nil {
		return nil, fmt.Errorf("failed to get content path relative to scripts path: %w", err)
	}

	depotDatas, err := createDataFromProjectDepots(project)
	if err != nil {
		return nil, fmt.Errorf("failed to create depot build data: %w", err)
	}

	return &AppBuildData{
		AppID:       project.Config.AppID,
		Description: project.Config.Description,
		Preview:     project.Config.Preview,
		Branch:      project.Config.Branch,
		ContentPath: contentPath,
		Depots:      depotDatas,
	}, nil
}

func createDataFromProjectDepots(project project.Project) ([]DepotBuildData, error) {
	var depots []DepotBuildData
	for _, depot := range project.Config.Depots {
		contentPath, err := project.GetDepotContentPathRelativeTo(project.GetScriptsPath(), depot)
		if err != nil {
			return nil, fmt.Errorf("failed to get content path relative to scripts path: %w", err)
		}

		scriptPath, err := project.GetDepotScriptPathRelativeTo(project.GetScriptsPath(), depot)
		if err != nil {
			return nil, fmt.Errorf("failed to get content path relative to scripts path: %w", err)
		}

		depots = append(depots, DepotBuildData{
			ID:          depot.ID,
			ContentPath: contentPath,
			ScriptPath:  scriptPath,
			SourceDepot: depot,
		})
	}
	return depots, nil
}

func createAppBuildFile(outputPath string, data AppBuildData) error {
	// load the embedded template
	tmplContent, err := templateFiles.ReadFile("app_build.vdf.tmpl")
	if err != nil {
		return fmt.Errorf("failed to read template file: %w", err)
	}

	// parse the template
	tmpl, err := template.New("appbuild").Parse(string(tmplContent))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// ensure the directories exist
	fileFolder := path.Dir(outputPath)
	if err := os.MkdirAll(fileFolder, 0755); err != nil {
		return fmt.Errorf("failed to create directory for app build script '%s': %w", fileFolder, err)
	}

	// create the output file
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file at '%s': %w", outputPath, err)
	}
	defer file.Close()

	// execute the template
	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

func createDepotBuildFile(outputPath string, data DepotBuildData) error {
	// load the embedded template
	tmplContent, err := templateFiles.ReadFile("depot_build.vdf.tmpl")
	if err != nil {
		return fmt.Errorf("failed to read template file: %w", err)
	}

	// parse the template
	tmpl, err := template.New("depotbuild").Parse(string(tmplContent))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// ensure the directories exist
	fileFolder := path.Dir(outputPath)
	if err := os.MkdirAll(fileFolder, 0755); err != nil {
		return fmt.Errorf("failed to create directory for depot build script '%s': %w", fileFolder, err)
	}

	// create the output file
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file at '%s': %w", outputPath, err)
	}
	defer file.Close()

	// execute the template
	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}
