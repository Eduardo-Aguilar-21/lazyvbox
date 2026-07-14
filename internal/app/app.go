package app

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/config"
	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/tui"
	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
	tea "github.com/charmbracelet/bubbletea"
)

func Run(cfg config.Config) error {
	logger := setupLogger(cfg.Debug)
	client, err := virtualbox.NewVBoxManageClient(cfg.VBoxManagePath, cfg.Timeout, logger)
	if err != nil {
		return err
	}
	ctx, cancel := tui.ContextWithSignal()
	defer cancel()
	version, err := client.Version(ctx)
	if err != nil {
		return fmt.Errorf("detect VirtualBox version: %w", err)
	}
	if logger != nil {
		logger.Printf("LazyVBox start, VirtualBox %s", version)
		defer logger.Print("LazyVBox close")
	}
	warnings := []string{}
	if runtime.GOOS == "linux" && os.Geteuid() == 0 {
		warnings = append(warnings, "LazyVBox is running as root. VirtualBox machines are registered per user, so expected VMs may not appear.")
	}
	m := tui.NewModel(client, tui.Options{
		Refresh: cfg.Refresh, Timeout: cfg.Timeout, ASCII: cfg.ASCII, NoColor: cfg.NoColor,
		VBoxVersion: version, Warnings: warnings,
	})
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx))
	_, err = p.Run()
	return err
}

func setupLogger(enabled bool) *log.Logger {
	if !enabled {
		return nil
	}
	path := filepath.Join(os.Getenv("HOME"), ".local", "state", "lazyvbox")
	if err := os.MkdirAll(path, 0o755); err != nil {
		path = filepath.Join(os.TempDir(), "lazyvbox")
		_ = os.MkdirAll(path, 0o755)
	}
	f, err := os.OpenFile(filepath.Join(path, "lazyvbox.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	return log.New(f, "", log.LstdFlags|log.Lmicroseconds)
}
