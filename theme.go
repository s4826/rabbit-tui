package main

import "github.com/gdamore/tcell/v2"

type Theme struct {
	initialized          bool
	InputFieldStyle      tcell.Style
	ListSelectBackground tcell.Color
}

var (
	defaultInputBackground  tcell.Color = tcell.GetColor("#2A282A")
	defaultInputForeground  tcell.Color = tcell.ColorWhite
	defaultSelectBackground tcell.Color = tcell.GetColor("#4A484B")
)

func DefaultTheme() *Theme {
	style := tcell.StyleDefault.
		Foreground(defaultInputForeground).
		Background(defaultInputBackground)
	return &Theme{
		InputFieldStyle:      style,
		ListSelectBackground: defaultSelectBackground,
	}
}
