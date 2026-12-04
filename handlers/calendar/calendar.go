// Package calendar shows the holidays package: the public holidays of a year
// and a business day calculator, on the calendar the app installed (Türkiye).
package calendar

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	core "github.com/ozkanozcan/ozsuite-go/holidays"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/holidays"
)

// maxDays bounds the calculator, so a typo cannot ask for decades.
const maxDays = 3650

// page is the data of the calendar view.
type page struct {
	Country   string
	FirstYear int
	LastYear  int
	Year      int
	Holidays  []core.Holiday
	// YearError is set when ?year= was not usable and the current year is shown.
	YearError string
	Calc      calc
}

// calc is the business day calculator: its inputs and its answer.
type calc struct {
	Date   string
	Days   int
	Error  string
	Result *result
}

// result is what the calendar says about the start date and the end date.
type result struct {
	Start date.Date
	End   date.Date
	// Between is the number of business days from Start (included) to End (excluded).
	Between int
}

// Show renders the holidays of ?year= (default: this year) and the answer of
// the calculator for ?date= and ?days=. Everything is a plain GET form.
func Show(r *web.Request) *web.Response {
	cal := holidays.From(r)
	first, last := cal.Country().SupportedYears()
	today := date.Today(r)

	view := page{Country: cal.Country().Name(), FirstYear: first, LastYear: last, Year: today.Year}
	view.Year, view.YearError = yearOf(r, view.Year, first, last)

	list, err := cal.Holidays(view.Year)
	if err != nil {
		return web.Fail(err)
	}
	view.Holidays = list

	view.Calc = calculate(r, cal, today, first, last)

	return web.View("calendar", view)
}

// yearOf reads ?year=, falling back to def with a message when it is unusable.
func yearOf(r *web.Request, def, first, last int) (int, string) {
	raw := strings.TrimSpace(r.URL.Query().Get("year"))
	if raw == "" {
		return def, ""
	}

	year, err := strconv.Atoi(raw)
	if err != nil || year < first || year > last {
		return def, fmt.Sprintf("The year must be between %d and %d.", first, last)
	}

	return year, ""
}

// calculate adds ?days= business days to ?date=. Without input it shows today
// plus five, so the panel is never empty.
func calculate(r *web.Request, cal *core.Calendar, today date.Date, first, last int) calc {
	c := calc{Date: today.String(), Days: 5}

	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		days, err := strconv.Atoi(raw)
		if err != nil || days < -maxDays || days > maxDays {
			c.Error = fmt.Sprintf("The number of days must be a whole number from -%d to %d.", maxDays, maxDays)
			return c
		}
		c.Days = days
	}

	start := today
	if raw := strings.TrimSpace(r.URL.Query().Get("date")); raw != "" {
		parsed, err := date.Parse(raw)
		if err != nil || parsed.Year < first || parsed.Year > last {
			c.Error = fmt.Sprintf("The date must be a day from %d to %d, written YYYY-MM-DD.", first, last)
			return c
		}
		start = parsed
		c.Date = raw
	}

	from := core.Date(start.Year, start.Month, start.Day)
	to, err := cal.AddBusinessDays(from, c.Days)
	if errors.Is(err, core.ErrYearOutOfRange) {
		c.Error = "That moves the date outside the years the calendar knows."
		return c
	}
	if err != nil {
		c.Error = err.Error()
		return c
	}

	between, err := cal.BusinessDaysBetween(from, to)
	if err != nil {
		c.Error = err.Error()
		return c
	}

	c.Result = &result{Start: start, End: date.Of(to), Between: between}

	return c
}
