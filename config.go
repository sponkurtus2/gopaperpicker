package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const APPNAME = "gopaperpicker"

type (
	errMsg error
)

type model struct {
	textInput      textinput.Model
	wallpaperInput string
	err            error
}

type Config struct {
	WallpaperDir string `json:"wallpaper_dir"`
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.KeyMsg:

		switch msg.Type {

		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit

			// Save the user value
		case tea.KeyEnter:
			m.wallpaperInput = m.textInput.Value()
			return validateFolder(m.wallpaperInput, m)
		}

	case errMsg:
		m.err = msg
		return m, nil
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func validateFolder(input string, m model) (tea.Model, tea.Cmd) {

	info, err := os.Stat(input)
	if os.IsNotExist(err) {
		m.err = fmt.Errorf("Folder '%s' does not exist.", input)
		return m, nil
	}

	if !info.IsDir() {
		m.err = fmt.Errorf("'%s' is a file.")
		return m, nil
	}

	err = saveConfig(input)
	if err != nil {
		m.err = fmt.Errorf("Error saving to config file.")
		return m, nil
	}

	m.err = nil
	return m, tea.Quit
}

func getConfigFilePath() (string, error) {
	// Get user file config
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	// Create full path for the config file
	appDir := filepath.Join(configDir, APPNAME)

	// Create folder
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}

	return filepath.Join(appDir, "config.json"), nil
}

func saveConfig(folderPath string) error {
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	cfg := Config{
		WallpaperDir: folderPath,
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func (m model) View() string {
	s := fmt.Sprintf(
		"Where is your wallpaper folder?\n\n%s\n\n%s",
		m.textInput.View(),
		"(Esc to quit)",
	) + "\n"

	if m.err != nil {
		s += fmt.Sprintf("\n\nError: %v", m.err)
	}

	return s + "\n"
}

func SetWallpaperDir() model {
	ti := textinput.New()
	ti.Placeholder = "Pictures/"
	ti.Focus()
	ti.CharLimit = 126
	ti.Width = 25

	// Liplgoss styles
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#A4AC96"))    // Texto amarillo
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#857F74")) // Cursor magenta

	return model{
		textInput: ti,
		err:       nil,
	}
}
