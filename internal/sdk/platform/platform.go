package platform

import (
	"boilerroom/internal/util"
	"fmt"
	"strings"
)

type Platform int

const (
	Win32 Platform = iota
	Win64
	Linux32
	Linux64
	MacOSX
)

func (p *Platform) GetBinaryPath() string {
	switch *p {
	case Win64:
		return "win64/steam_api64.dll"
	case MacOSX:
		return "osx/libsteam_api.dylib"
	case Linux32:
		return "linux32/libsteam_api.so"
	case Linux64:
		return "linux64/libsteam_api.so"
	default:
		return "steam_api.dll"
	}
}

// Platforms returns a slice of all available platform names
func Platforms() []string {
	return []string{
		util.ToPtr(Win32).String(),
		util.ToPtr(Win64).String(),
		util.ToPtr(Linux32).String(),
		util.ToPtr(Linux64).String(),
		util.ToPtr(MacOSX).String(),
	}
}

// ParsePlatform converts a string to a Platform
func ParsePlatform(s string) (Platform, error) {
	switch strings.ToLower(s) {
	case "win32":
		return Win32, nil
	case "win64":
		return Win64, nil
	case "linux32":
		return Linux32, nil
	case "linux64":
		return Linux64, nil
	case "macosx", "macos":
		return MacOSX, nil
	default:
		return -1, fmt.Errorf("invalid platform: %s", s)
	}
}

// String returns the string representation of the platform
func (p *Platform) String() string {
	switch *p {
	case Win32:
		return "win32"
	case Win64:
		return "win64"
	case Linux32:
		return "linux32"
	case Linux64:
		return "linux64"
	case MacOSX:
		return "macosx"
	default:
		return "unknown"
	}
}

// MarshalYAML implements yaml.Marshaler
func (p Platform) MarshalYAML() (interface{}, error) {
	return p.String(), nil
}

// UnmarshalYAML implements yaml.Unmarshaler
func (p *Platform) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}

	switch strings.ToLower(s) {
	case "win32":
		*p = Win32
	case "win64":
		*p = Win64
	case "linux32":
		*p = Linux32
	case "linux64":
		*p = Linux64
	case "macosx", "macos":
		*p = MacOSX
	default:
		return fmt.Errorf("invalid platform: %s", s)
	}

	return nil
}
