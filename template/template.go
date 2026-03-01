package template

import (
	"bytes"
	"os"
	"path/filepath"
	"text/template"

	"ttheme/config"
)

func Render(templatePath string, palette config.Palette) (string, error) {
	expandedPath, err := config.ExpandPath(templatePath)
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(expandedPath)
	if err != nil {
		return "", err
	}

	tmpl, err := template.New("theme").Parse(string(content))
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, palette.ToMap()); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func Write(templatePath, outputPath string, palette config.Palette) error {
	rendered, err := Render(templatePath, palette)
	if err != nil {
		return err
	}

	expandedOutput, err := config.ExpandPath(outputPath)
	if err != nil {
		return err
	}

	dir := filepath.Dir(expandedOutput)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(expandedOutput, []byte(rendered), 0644)
}
