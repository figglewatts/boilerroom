# boilerroom
Utility for building Steam games with `steamcmd`. Makes life a bit easier.

Binaries coming soon!

## Prerequisites
- You will need to have `steamcmd` installed.
- You will also need a copy of the Steamworks SDK.

## Basics
1. Run `boilerroom init` to initialize a project. This will create a project file (`boiler.yaml`) and all of the directories you need to run `steamcmd` to upload your game build.
2. Fill out all of the info it prompts you for. You'll need to have the Steamworks backend open to get some of this information (like app IDs and depot IDs). You'll also need the path to where you installed the Steamworks SDK.
3. Populate the content directories with files for your game's depots.
4. Run `boilerroom build` in the same directory as your project file (`boiler.yaml`) to build your game.

## Advanced tips
- You can use `preBuildCommand` in your `boiler.yaml` to run commands before building your app and depots. You could use this to download and extract a build of your game.

## Usage

### `boilerroom`
```
CLI helper for deploying to Steam with steamcmd

Usage:
  boilerroom [command]

Available Commands:
  build       Run the build scripts to deploy depots
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  init        Initialise steamcmd directories and scripts

Flags:
  -h, --help   help for boilerroom

Use "boilerroom [command] --help" for more information about a command.
```

### `boilerroom init`
```
Initialise steamcmd directories and scripts

Usage:
  boilerroom init [dir] [flags]

Flags:
  -h, --help                  help for init
  -f, --project-file string   Path to project file to create (default "boiler.yaml")
```

### `boilerroom build`
```
Run the build scripts to deploy depots

Usage:
  boilerroom build [flags]

Flags:
  -h, --help                  help for build
  -f, --project-file string   Path to project file to load (default "boiler.yaml")
```