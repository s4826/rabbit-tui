package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Global application state
type Shoveler struct {
	app          *tview.Application
	pages        *tview.Pages
	searchPage   *SearchPage
	rabbitConfig *RabbitConfig
}

var shoveler *Shoveler

var logger *log.Logger

func main() {
	logFile, err := os.OpenFile(".local/tui.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	logger = log.New(logFile, "[tui-log] ", log.Ldate|log.Ltime)
	if err != nil {
		logger.Fatal(err)
	}

	app := tview.NewApplication()
	pages := tview.NewPages()
	shoveler = &Shoveler{
		app:   app,
		pages: pages,
	}
	initPages(shoveler)
	app.SetInputCapture(getKeyHandler(shoveler))
	app.SetAfterDrawFunc(func(screen tcell.Screen) {
		screen.SetCursorStyle(tcell.CursorStyleBlinkingBar)
	})
	if err := app.SetRoot(pages, true).SetFocus(pages).Run(); err != nil {
		panic(err)
	}
}

func getKeyHandler(s *Shoveler) func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == '/' && !s.searchPage.SearchBar.HasFocus() {
			s.app.SetFocus(s.searchPage.SearchBar)
			return nil
		} else if event.Key() == tcell.KeyCtrlE {
			s.pages.ShowPage("page-envmodal")
			s.pages.HidePage("page-search")
			return nil
		}
		return event
	}
}

func initEnvironmentModal(s *Shoveler) {
	modal := tview.NewModal().
		SetText("Choose an environment").
		AddButtons([]string{"dev", "int", "emr", "ppr", "prd"})

	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'h' {
			return tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone)
		}
		if event.Rune() == 'l' {
			return tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone)
		}
		return event
	})

	s.pages.AddPage("page-envmodal", modal, true, true)
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		initRabbitEnvironment(s, buttonLabel)
		s.pages.SwitchToPage("page-search")
	})
}

func initPages(shoveler *Shoveler) {
	initEnvironmentModal(shoveler)
	initSearch(shoveler)
}

func fatalError(s *Shoveler, err error) {
	errMsg := tview.NewTextArea().
		SetWordWrap(true).
		SetText(fmt.Sprintf("A fatal error occurred\n%s\n\nPress any key to exit", err), false).
		SetTextStyle(tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlue))
	errMsg.SetBorder(true).
		SetInputCapture(func(_ *tcell.EventKey) *tcell.EventKey {
			s.app.Stop()
			return nil
		})
	flex := tview.NewFlex().SetDirection(tview.FlexColumn)
	flex.AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(errMsg, 8, 0, false).
			AddItem(nil, 0, 1, false), 0, 1, false).
		AddItem(nil, 0, 1, false)
	s.pages.Clear()
	s.pages.AddAndSwitchToPage("page-error", flex, true)
	s.app.SetFocus(errMsg)
}
