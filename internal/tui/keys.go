package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	QuitNow key.Binding
}

var Keys = keyMap{
	QuitNow: key.NewBinding(key.WithKeys("ctrl+c")),
}
