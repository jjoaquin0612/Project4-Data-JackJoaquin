package gui

import (
	"database/sql"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"Project4-JackJoaquin/database"
)

func Run(db *sql.DB) {
	a := app.New()
	w := a.NewWindow("Tech Jobs and the American Dream")
	w.Resize(fyne.NewSize(1200, 800))

	tabs := container.NewAppTabs(
		container.NewTabItem("Tech Jobs by Salary", jobFinderTab(db)),
		container.NewTabItem("American Dream", dreamTab(db)),
		container.NewTabItem("Career Pay Ladder", ladderTab(db)),
	)
	w.SetContent(tabs)
	w.ShowAndRun()
}

// commas turns 57300 into "57,300".
func commas(n float64) string {
	s := strconv.FormatInt(int64(math.Round(n)), 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// money shows a dollar amount, or "not available" when BLS had no figure.
// uses commas function
func money(n sql.NullFloat64) string {
	if !n.Valid {
		return "not available"
	}
	return "$" + commas(n.Float64)
}

//tab 1: find tech jobs

func jobFinderTab(db *sql.DB) fyne.CanvasObject {
	stateSelect := widget.NewSelect(database.StateNames(db), nil)
	stateSelect.PlaceHolder = "Choose a state"

	salaryEntry := widget.NewEntry()
	salaryEntry.SetPlaceHolder("For example: '100000'")

	var jobs []database.Job
	var state string

	// the detail area; every line says what it is
	heading := widget.NewLabelWithStyle("Choose a state and a salary, then click 'Find jobs'.",
		fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	heading.Wrapping = fyne.TextWrapWord
	jobTitle := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	numJobs := widget.NewLabel("")
	entry := widget.NewLabel("")
	twoYears := widget.NewLabel("")
	median := canvas.NewText("", color.NRGBA{R: 0, G: 150, B: 60, A: 255}) // happy green
	median.TextSize = 16
	median.TextStyle = fyne.TextStyle{Bold: true}
	senior := widget.NewLabel("")
	top := widget.NewLabel("")
	note := widget.NewLabel("")
	note.TextStyle = fyne.TextStyle{Italic: true}
	note.Wrapping = fyne.TextWrapWord
	detail := container.NewVBox(jobTitle, numJobs, entry, twoYears, median, senior, top, note)

	list := widget.NewList(
		func() int { return len(jobs) },
		func() fyne.CanvasObject {
			return widget.NewLabel("a long occupation title goes here (median $000,000)")
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("%s (median $%s)", jobs[i].Title, commas(jobs[i].Median)))
		},
	)

	list.OnSelected = func(id widget.ListItemID) {
		d := database.GetJobDetail(db, state, jobs[id].Code)
		jobTitle.SetText(d.Title + " in " + state)
		median.Text = "Median salary (the typical worker): " + money(d.Median)
		median.Refresh()
		if d.TotEmp.Valid {
			numJobs.SetText("Number of jobs of this type in the state: " + commas(d.TotEmp.Float64))
		} else {
			numJobs.SetText("Number of jobs of this type in the state: not available")
		}
		entry.SetText("Entry-level salary (10th percentile): " + money(d.P10))
		twoYears.SetText("Salary after about 2 years (25th percentile): " + money(d.P25))
		senior.SetText("Very senior, usually 20+ years (75th percentile): " + money(d.P75))
		top.SetText("Top earners (90th percentile): " + money(d.P90))
	}

	find := widget.NewButton("Find jobs", func() {
		minSalary, err := strconv.ParseFloat(salaryEntry.Text, 64)
		if stateSelect.Selected == "" || err != nil {
			heading.SetText("Please choose a state and type the salary as a plain number, like '100000'.")
			return
		}
		state = stateSelect.Selected
		jobs = database.TechJobs(db, state, minSalary)
		list.UnselectAll()
		list.Refresh()
		heading.SetText(fmt.Sprintf("%d tech jobs in %s have a median salary of at least $%s. Click one for details.",
			len(jobs), state, commas(minSalary)))
		jobTitle.SetText("")
		numJobs.SetText("")
		entry.SetText("")
		twoYears.SetText("")
		median.Text = ""
		median.Refresh()
		senior.SetText("")
		top.SetText("")
		note.SetText("")
	})

	controls := container.NewVBox(
		widget.NewLabel("State:"), stateSelect,
		widget.NewLabel("Salary you want (median annual pay in dollars, from 8-10 years in the industry):"), salaryEntry,
		find,
		heading,
	)
	return container.NewBorder(controls, nil, nil, nil,
		container.NewHSplit(list, container.NewVScroll(detail)))
}

// tab 2: years to the American Dream
func yearsToDream(cost, p10, p25, median, p75 float64) float64 {
	stages := []struct{ years, salary float64 }{{2, p10}, {7, p25}, {11, median}}
	earned, years := 0.0, 0.0
	for _, s := range stages {
		if earned+s.years*s.salary >= cost { // the goal is reached partway through this stage
			return years + (cost-earned)/s.salary
		}
		earned += s.years * s.salary
		years += s.years
	}
	return years + (cost-earned)/p75
}

func dreamColor(years float64) color.Color {
	switch {
	case years <= 38: // retire by about 60
		return color.NRGBA{R: 120, G: 200, B: 120, A: 255} // green
	case years <= 43: // retire by about 65
		return color.NRGBA{R: 120, G: 170, B: 230, A: 255} // blue
	case years <= 45: // ASK INSTRUCTOR: the assignment says 43 here, but the pattern suggests 45
		return color.NRGBA{R: 240, G: 220, B: 100, A: 255} // yellow
	default: // ASK INSTRUCTOR: what color is 45 to 50 years, versus over 50?
		return color.NRGBA{R: 240, G: 160, B: 70, A: 255} // orange
	}
}

func dreamTab(db *sql.DB) fyne.CanvasObject {
	var jobs []database.Job

	jobSelect := widget.NewSelect(nil, nil)
	jobSelect.PlaceHolder = "Choose a tech job"

	// picking a state fills the job dropdown with that state's tech jobs
	stateSelect := widget.NewSelect(database.StateNames(db), func(state string) {
		jobs = database.TechJobs(db, state, 0)
		var titles []string
		for _, j := range jobs {
			titles = append(titles, j.Title)
		}
		jobSelect.Options = titles
		jobSelect.ClearSelected()
		jobSelect.Refresh()
	})
	stateSelect.PlaceHolder = "Choose a state"

	resultText := widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	resultText.Wrapping = fyne.TextWrapWord
	background := canvas.NewRectangle(color.Transparent)
	result := container.NewStack(background, container.NewPadded(resultText))

	calc := widget.NewButton("Calculate years to the American Dream", func() {
		i := jobSelect.SelectedIndex()
		if stateSelect.Selected == "" || i < 0 {
			resultText.SetText("Please choose a state and a job first.")
			return
		}
		state := stateSelect.Selected

		cost, ok := database.DreamCost(db, state)
		if !ok {
			resultText.SetText("There is no American Dream cost data for " + state + ".")
			return
		}
		d := database.GetJobDetail(db, state, jobs[i].Code)
		if !d.P10.Valid || !d.P25.Valid || !d.Median.Valid || !d.P75.Valid {
			resultText.SetText("This job is missing salary data in " + state + ", so the years can't be calculated.")
			return
		}

		years := yearsToDream(cost, d.P10.Float64, d.P25.Float64, d.Median.Float64, d.P75.Float64)
		background.FillColor = dreamColor(years)
		background.Refresh()
		resultText.SetText(fmt.Sprintf(
			"A %s in %s needs about %.0f years of work to earn the American Dream cost of $%s.",
			d.Title, state, math.Ceil(years), commas(cost)))
	})

	explanation := widget.NewLabel("Years of work needed to earn the Visual Capitalist 'American Dream' cost for the state, " +
		"assuming 2 years at the entry-level salary, 7 years at the 25th percentile, 11 years at the median, " +
		"and every remaining year at the 75th percentile.")
	explanation.Wrapping = fyne.TextWrapWord

	controls := container.NewVBox(
		explanation,
		widget.NewLabel("State:"), stateSelect,
		widget.NewLabel("Tech job:"), jobSelect,
		calc,
	)
	return container.NewBorder(controls, nil, nil, nil, result)
}

// tab 3: career pay ladder (every job, every state)

func ladderTab(db *sql.DB) fyne.CanvasObject {
	var all, jobs []database.LadderJob
	var state string
	var list *widget.List

	// right-hand detail area
	jobHeading := widget.NewLabelWithStyle("Choose a state, then click a job in the list.",
		fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	jobHeading.Wrapping = fyne.TextWrapWord
	median := canvas.NewText("", color.NRGBA{R: 0, G: 150, B: 60, A: 255}) // happy green
	median.TextSize = 16
	median.TextStyle = fyne.TextStyle{Bold: true}

	levelNames := []string{
		"Entry level (10th percentile)",
		"After about 2 years (25th percentile)",
		"Median, the typical worker (50th percentile)",
		"Very senior, usually 20+ years (75th percentile)",
		"Top earners (90th percentile)",
	}
	bars := make([]*widget.ProgressBar, 5)
	barRows := container.NewVBox()
	for i := range bars {
		bars[i] = widget.NewProgressBar()
		barRows.Add(widget.NewLabel(levelNames[i]))
		barRows.Add(bars[i])
	}

	summary := widget.NewLabel("")
	summary.Wrapping = fyne.TextWrapWord

	// clearDetail empties the right-hand side
	clearDetail := func(message string) {
		jobHeading.SetText(message)
		median.Text = ""
		median.Refresh()
		for k := range bars {
			bars[k].Max = 1
			bars[k].TextFormatter = func() string { return "" }
			bars[k].SetValue(0)
		}
		summary.SetText("")
	}

	list = widget.NewList(
		func() int { return len(jobs) },
		func() fyne.CanvasObject { return widget.NewLabel("a long occupation title (median $000,000)") },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("%s (median %s)", jobs[i].Title, money(jobs[i].Median)))
		},
	)

	list.OnSelected = func(id widget.ListItemID) {
		d := database.GetJobDetail(db, state, jobs[id].Code)
		jobHeading.SetText(d.Title + " in " + state)
		median.Text = "Median salary: " + money(d.Median)
		median.Refresh()

		if !d.P10.Valid || !d.P25.Valid || !d.Median.Valid || !d.P75.Valid || !d.P90.Valid {
			for k := range bars {
				bars[k].Max = 1
				bars[k].TextFormatter = func() string { return "not available" }
				bars[k].SetValue(0)
			}
			summary.SetText("At least one pay level is missing for this job in " + state +
				" (BLS hides some figures and does not report very high wages), " +
				"so the ladder, gap, and ratio can't be calculated.")
			return
		}

		entry, top, mid := d.P10.Float64, d.P90.Float64, d.Median.Float64
		levels := []float64{entry, d.P25.Float64, mid, d.P75.Float64, top}
		for k := range bars {
			v := levels[k]
			bars[k].Max = top
			bars[k].TextFormatter = func() string { return "$" + commas(v) }
			bars[k].SetValue(v)
		}

		summary.SetText(fmt.Sprintf(
			"Dollar gap (top earners minus entry level): $%s\n"+
				"Ratio (top earners divided by entry level): %.1f times as much\n"+
				"Pay growth from entry level to the median: %.0f%%\n\n",
			commas(top-entry), top/entry, (mid-entry)/entry*100))
	}

	// the search box narrows the list as you type
	filter := widget.NewEntry()
	filter.SetPlaceHolder("Type part of a job title to search, like 'Nurse' or 'Engineer'")
	applyFilter := func() {
		jobs = nil
		q := strings.ToLower(strings.TrimSpace(filter.Text))
		for _, j := range all {
			if strings.Contains(strings.ToLower(j.Title), q) {
				jobs = append(jobs, j)
			}
		}
		list.UnselectAll()
		list.Refresh()
	}
	filter.OnChanged = func(string) { applyFilter() }

	stateSelect := widget.NewSelect(database.StateNames(db), func(s string) {
		state = s
		all = database.AllJobs(db, state)
		filter.SetText("")
		applyFilter()
		clearDetail(fmt.Sprintf("%d job titles in %s. Click one for its pay ladder.", len(all), state))
	})
	stateSelect.PlaceHolder = "Choose a state"

	explanation := widget.NewLabel("How much can pay grow in a career? Each job shows its median salary, the dollar gap " +
		"between top earners (90th percentile) and entry level (10th percentile), and the ratio between them.")
	explanation.Wrapping = fyne.TextWrapWord

	controls := container.NewVBox(
		explanation,
		widget.NewLabel("State:"), stateSelect,
		widget.NewLabel("Search job titles:"), filter,
	)
	detail := container.NewVScroll(container.NewVBox(jobHeading, median, barRows, summary))
	split := container.NewHSplit(list, detail)
	split.Offset = 0.55
	return container.NewBorder(controls, nil, nil, nil, split)
}
