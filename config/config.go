package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Palette struct {
	Bg     string `toml:"bg"`
	Bg2    string `toml:"bg2"`
	Border string `toml:"border"`
	Fg     string `toml:"fg"`
	Muted  string `toml:"muted"`
	Accent string `toml:"accent"`
	Dim    string `toml:"dim"`
	Danger string `toml:"danger"`
	Green  string `toml:"green"`
}

type App struct {
	Name     string `toml:"name"`
	Template string `toml:"template"`
	Output   string `toml:"output"`
}

type Config struct {
	Palette Palette `toml:"palette"`
	Apps    []App   `toml:"apps"`
}

func ExpandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

func GetConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "ttheme", "palette.toml"), nil
}

func Load() (*Config, error) {
	path, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found at %s. Please create it first", path)
	}

	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func Save(cfg *Config) error {
	path, err := GetConfigPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return toml.NewEncoder(f).Encode(cfg)
}

func (p Palette) ToMap() map[string]string {
	return map[string]string{
		"bg":     p.Bg,
		"bg2":    p.Bg2,
		"border": p.Border,
		"fg":     p.Fg,
		"muted":  p.Muted,
		"accent": p.Accent,
		"dim":    p.Dim,
		"danger": p.Danger,
		"green":  p.Green,
	}
}
