package main

import (
	"bufio"
	"cmp"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var (
	matchColor   = "[green]"
	noMatchColor = "[white]"
)

type Queue struct {
	show        bool
	name        string
	matchString string
	matchRank   int
	consumers   int
	ready       int
	unacked     int
}

type SearchPage struct {
	SearchBar  *tview.InputField
	QueuePanel *QueuePanel
}

type QueuePanel struct {
	List   *tview.List
	Queues []*Queue
}

var searchBar *tview.InputField
var queuePanel *QueuePanel
var theme *Theme

func initSearch(s *Shoveler) {

	theme = DefaultTheme()
	defaultInputStyle := theme.InputFieldStyle

	searchBar = tview.NewInputField().
		SetFieldStyle(defaultInputStyle).
		SetPlaceholder("Type a queue name").
		SetPlaceholderStyle(defaultInputStyle).
		SetChangedFunc(func(text string) {
			for _, queue := range queuePanel.Queues {
				if matchingIndexes, rank := rankWithIndexes(text, queue.name); rank != -1 {
					queue.matchString = buildFuzzyMatchString(queue.name, matchingIndexes)
					queue.show = true
				} else {
					queue.matchString = ""
					queue.show = false
				}
			}
			go s.app.QueueUpdateDraw(queuePanel.refreshList)
		}).
		SetDoneFunc(func(key tcell.Key) {
			s.app.SetFocus(s.searchPage.QueuePanel.List)
		})

	searchBar.SetBorder(true).
		SetTitle("Search").
		SetBorderPadding(0, 0, 1, 1).
		SetInputCapture(searchBarKeyHandler(searchBar))

	queuePanel = newQueuePanel()
	searchFlex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(searchBar, 3, 0, false).
		AddItem(queuePanel.List, 0, 1, false)

	searchFlex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			if queuePanel.List.HasFocus() {
				s.app.SetFocus(searchBar)
				return nil
			} else if searchBar.HasFocus() {
				s.app.SetFocus(queuePanel.List)
				return nil
			}
		}
		return event
	})

	s.pages.AddPage("page-search", searchFlex, true, false)
	s.searchPage = &SearchPage{
		SearchBar:  searchBar,
		QueuePanel: queuePanel,
	}
}

func newQueuePanel() *QueuePanel {
	panel := &QueuePanel{}
	panel.initQueues()
	panel.refreshList()
	return panel
}

func (q *QueuePanel) refreshList() {
	logger.Println("initializing queue panel")
	if len(q.Queues) == 0 {
		q.initQueues()
	}
	if q.List == nil {
		q.List = tview.NewList().
			ShowSecondaryText(false).
			SetSelectedFocusOnly(true).
			SetSelectedBackgroundColor(theme.ListSelectBackground)
		q.List.SetTitle("Queues").
			SetInputCapture(listKeyHandler).
			SetTitleAlign(tview.AlignLeft).
			SetBorderPadding(1, 0, 2, 2).
			SetBorder(true)
	} else {
		logger.Println("clearing queue list")
		q.List.Clear()
	}
	sortedQueues := slices.SortedFunc(slices.Values(q.Queues), queueComparator)
	for _, queue := range sortedQueues {
		if queue.show {
			logger.Printf("adding queue to list: %s", queue.name)
			if queue.matchString == "" {
				q.List.AddItem(queue.name, "", 0, nil)
			} else {
				q.List.AddItem(queue.matchString, "", 0, nil)
			}
		}
	}
	logger.Printf("initialized queue panel with %d items", q.List.GetItemCount())
}

func (q *QueuePanel) initQueues() {
	file, err := os.Open(".local/queues.txt")
	logger.Println("reading queues from file")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		q.Queues = append(q.Queues, &Queue{name: line, show: true})
	}
}

func searchBarKeyHandler(f *tview.InputField) func(*tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlBackslash {
			f.SetText("")
			return nil
		}
		return event
	}
}

func listKeyHandler(event *tcell.EventKey) *tcell.EventKey {
	if event.Rune() == 'j' || event.Key() == tcell.KeyCtrlN {
		return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	} else if event.Rune() == 'k' || event.Key() == tcell.KeyCtrlP {
		return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
	}
	return event
}

// Build a string with tview color tags to highlight fuzzy search character matches
func buildFuzzyMatchString(target string, indexes []int) string {
	i := 0
	var builder strings.Builder
	if indexes[i] == 1 {
		builder.WriteString(matchColor)
	} else {
		builder.WriteString(noMatchColor)
	}
	builder.Write([]byte{target[i]})
	for i := 1; i < len(indexes); i++ {
		if indexes[i] == 1 && indexes[i-1] == 0 {
			builder.WriteString(matchColor)
		} else if indexes[i] == 0 && indexes[i-1] == 1 {
			builder.WriteString(noMatchColor)
		}
		builder.Write([]byte{target[i]})
	}
	return builder.String()
}

func queueComparator(one, two *Queue) int {
	if one.matchRank != -1 && two.matchRank == -1 {
		return -1
	} else if one.matchRank == -1 && two.matchRank != -1 {
		return 1
	}
	return cmp.Compare(one.matchRank, two.matchRank)
}

// Credit for the original `rank` code goes to by Peter Lithammer
// https://github.com/lithammer/fuzzysearch
//
// It was modified to include match indexes for formatting
func rankWithIndexes(src, tar string) ([]int, int) {
	source := strings.ToLower(src)
	target := strings.ToLower(tar)
	lenDiff := len(target) - len(source)

	if lenDiff < 0 {
		return nil, -1
	}

	nums := make([]int, len(target))
	for i := range len(nums) {
		nums[i] = 0
	}
	if lenDiff == 0 && source == target {
		for i := range len(nums) {
			nums[i] = 1
		}
		return nums, 0
	}

	runeDiff := 0
	j := -1
Outer:
	for _, r1 := range source {
		for i, r2 := range target {
			j += utf8.RuneLen(r2)
			if r1 == r2 {
				nums[j] = 1
				target = target[i+utf8.RuneLen(r2):]
				continue Outer
			} else {
				runeDiff++
			}
		}
		return nil, -1
	}

	// Count up remaining char
	runeDiff += utf8.RuneCountInString(target)

	return nums, runeDiff
}

