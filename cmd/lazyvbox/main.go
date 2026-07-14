package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/app"
	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/config"
	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/version"
	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
)

func main() {
	cfg := config.Default()
	showVersion := false
	fs := flag.NewFlagSet("lazyvbox", flag.ExitOnError)
	fs.DurationVar(&cfg.Refresh, "refresh", cfg.Refresh, "automatic refresh interval")
	fs.DurationVar(&cfg.Timeout, "timeout", cfg.Timeout, "VBoxManage command timeout")
	fs.StringVar(&cfg.VBoxManagePath, "vboxmanage", "", "path to VBoxManage executable")
	fs.BoolVar(&cfg.ASCII, "ascii", false, "use ASCII state indicators")
	fs.BoolVar(&cfg.NoColor, "no-color", os.Getenv("NO_COLOR") != "", "disable color output")
	fs.BoolVar(&cfg.Debug, "debug", false, "write debug logs to ~/.local/state/lazyvbox/lazyvbox.log")
	fs.BoolVar(&showVersion, "version", false, "print version and exit")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "LazyVBox manages local VirtualBox machines from a TUI.\n\nUsage:\n  lazyvbox [options]\n\nOptions:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if showVersion {
		fmt.Printf("LazyVBox %s\ncommit: %s\nbuilt: %s\ngo: %s\n", version.Version, version.Commit, version.Date, runtime.Version())
		return
	}
	if err := app.Run(cfg); err != nil {
		if errors.Is(err, virtualbox.ErrVBoxManageNotFound) {
			fmt.Fprintln(os.Stderr, "VBoxManage was not found.\n\nInstall VirtualBox or provide the executable path:\n\nlazyvbox --vboxmanage /path/to/VBoxManage")
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}
