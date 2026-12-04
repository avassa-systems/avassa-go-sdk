package avassasdk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveProfilesBaseDir(profilePath string) (string, error) {
	if baseDir := strings.TrimSpace(profilePath); baseDir != "" {
		return baseDir, nil
	}
	if envPath := strings.TrimSpace(os.Getenv("AVASSA_PROFILE_DIR")); envPath != "" {
		return envPath, nil
	}
	if envPath := strings.TrimSpace(os.Getenv("SUPCTL_PROFILE_DIR")); envPath != "" {
		return envPath, nil
	}

	configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if configHome == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not determine home directory: %w", err)
		}
		configHome = filepath.Join(homeDir, ".config")
	}
	return filepath.Join(configHome, "supctl", "profiles"), nil
}

type profileConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type profileUser struct {
	Token string `json:"token"`
}

func loadProfile(profileName, profilePath string) (string, string, error) {
	name := strings.TrimSpace(profileName)
	if name == "" {
		return "", "", fmt.Errorf("profile name cannot be empty")
	}
	baseDir, err := resolveProfilesBaseDir(profilePath)
	if err != nil {
		return "", "", err
	}
	dir := filepath.Join(baseDir, name)

	var cfg profileConfig
	cfgData, err := os.ReadFile(filepath.Join(dir, "cfg"))
	if err != nil {
		return "", "", fmt.Errorf("could not read profile config %s: %w", dir, err)
	}
	if err := json.Unmarshal(cfgData, &cfg); err != nil {
		return "", "", fmt.Errorf("could not parse profile config %s: %w", dir, err)
	}

	var user profileUser
	userData, err := os.ReadFile(filepath.Join(dir, "user"))
	if err != nil {
		return "", "", fmt.Errorf("could not read profile user %s: %w", dir, err)
	}
	if err := json.Unmarshal(userData, &user); err != nil {
		return "", "", fmt.Errorf("could not parse profile user %s: %w", dir, err)
	}

	return fmt.Sprintf("https://%s:%d", cfg.Host, cfg.Port), user.Token, nil
}

// ResolveCredentials resolves the API base URL and bearer token from the
// provided explicit values, profile, or environment variables.
//
// Precedence:
//  1. Explicit profileName → LoadProfile
//  2. Explicit baseURL + token
//  3. AVASSA_PROFILE env var → LoadProfile
//  4. AVASSA_API_URL + AVASSA_AUTH_TOKEN env vars
func ResolveCredentials(profileName, profilePath, explicitBaseURL, explicitToken string) (string, string, error) {
	profileName = strings.TrimSpace(profileName)
	profilePath = strings.TrimSpace(profilePath)
	explicitBaseURL = strings.TrimSpace(explicitBaseURL)
	explicitToken = strings.TrimSpace(explicitToken)

	if profileName != "" {
		apiURL, token, err := loadProfile(profileName, profilePath)
		if err != nil {
			return "", "", fmt.Errorf("failed to load profile %q: %w", profileName, err)
		}
		return apiURL, token, nil
	}

	seedURL, seedToken := "", ""
	if envProfile := strings.TrimSpace(os.Getenv("AVASSA_PROFILE")); envProfile != "" {
		apiURL, token, err := loadProfile(envProfile, profilePath)
		if err != nil {
			return "", "", fmt.Errorf("failed to load profile %q from env: %w", envProfile, err)
		}
		seedURL, seedToken = apiURL, token
	} else {
		seedURL = strings.TrimSpace(os.Getenv("AVASSA_API_URL"))
		seedToken = strings.TrimSpace(os.Getenv("AVASSA_AUTH_TOKEN"))
	}

	baseURL := seedURL
	token := seedToken
	if explicitBaseURL != "" {
		baseURL = explicitBaseURL
	}
	if explicitToken != "" {
		token = explicitToken
	}

	if baseURL == "" && token == "" {
		return "", "", fmt.Errorf(
			"no credentials: set 'profile' (or AVASSA_PROFILE) or set 'api_url'+'auth_token' (or AVASSA_API_URL+AVASSA_AUTH_TOKEN)",
		)
	}
	if baseURL == "" {
		return "", "", fmt.Errorf("missing API URL: set AVASSA_API_URL or provide api_url")
	}
	if token == "" {
		return "", "", fmt.Errorf("missing auth token: set AVASSA_AUTH_TOKEN or provide auth_token")
	}
	return baseURL, token, nil
}
