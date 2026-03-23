package runtime

import (
	"os"
	"os/user"
	"path/filepath"
)

const (
	envConfigPath      = "FOCUS_CONFIG_PATH"
	envLaunchdLabel    = "FOCUS_LAUNCHD_LABEL"
	envLaunchdPlist    = "FOCUS_LAUNCHD_PLIST"
	envAnchor          = "FOCUS_PF_ANCHOR"
	defaultAnchor      = "com.apple/focuscli"
	defaultLaunchLabel = "com.supperdoggy.focuscli.daemon"
)

func ConfigPath() string {
	if path := os.Getenv(envConfigPath); path != "" {
		return path
	}
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && sudoUser != "root" {
		if u, err := user.Lookup(sudoUser); err == nil && u.HomeDir != "" {
			return filepath.Join(u.HomeDir, ".focus-cli", "config.json")
		}
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "./focus-cli-config.json"
	}
	return filepath.Join(home, ".focus-cli", "config.json")
}

func AnchorName() string {
	if anchor := os.Getenv(envAnchor); anchor != "" {
		return anchor
	}
	return defaultAnchor
}

func LaunchdLabel() string {
	if label := os.Getenv(envLaunchdLabel); label != "" {
		return label
	}
	return defaultLaunchLabel
}

func LaunchdPlistPath(label string) string {
	if path := os.Getenv(envLaunchdPlist); path != "" {
		return path
	}
	return filepath.Join("/Library/LaunchDaemons", label+".plist")
}
