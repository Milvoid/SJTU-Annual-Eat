package main

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"
	"time"

	"SJTU-Annual-Eat/analysis"
)

//go:embed templates/*
var assets embed.FS
var words = loadCopy()
var pages = template.Must(template.New("pages").Funcs(template.FuncMap{
	"inc":        func(i int) int { return i + 1 },
	"word":       word,
	"titleParts": strings.Fields,
	"largeMoney": func(value string) bool { n, err := strconv.ParseFloat(value, 64); return err == nil && n > 10000 },
	"css":        func(name string) template.CSS { return template.CSS(asset(name + ".css")) },
	"js":         func(name string) template.JS { return template.JS(asset(name + ".js")) },
	"art":        illustration,
}).ParseFS(assets, "templates/*.html"))

func asset(name string) string {
	b, err := assets.ReadFile("templates/" + name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func loadCopy() map[string]any {
	var catalog map[string]any
	if err := json.Unmarshal([]byte(asset("copy.json")), &catalog); err != nil {
		panic(err)
	}
	return catalog
}

func word(key string, pairs ...any) string {
	var item any = words
	for _, part := range strings.Split(key, ".") {
		obj, _ := item.(map[string]any)
		item = obj[part]
	}
	if choices, ok := item.([]any); ok {
		item = choices[rand.IntN(len(choices))]
	}
	value, ok := item.(string)
	if !ok {
		return key
	}
	substitutions := make([]string, 0, len(pairs))
	for i := 0; i < len(pairs); i += 2 {
		substitutions = append(substitutions, "{"+pairs[i].(string)+"}", fmt.Sprint(pairs[i+1]))
	}
	return strings.NewReplacer(substitutions...).Replace(value)
}

var drawings = template.Must(template.ParseFS(assets, "templates/illustrations.svg"))

func illustration(name string) (template.HTML, error) {
	var b bytes.Buffer
	err := drawings.ExecuteTemplate(&b, name, nil)
	return template.HTML(b.String()), err
}

func money(amount float64) string { return fmt.Sprintf("%.2f", amount) }

type monthBar struct {
	Month       int
	Amount, Tip string
	Percent     float64
	Peak, Zero  bool
}
type dayStep struct {
	Label, Value, Line string
	Begin, End         int
}
type hourArc struct {
	D           string
	Intensity   float64
	Hour, Count int
}
type placeRow struct {
	Nested               []placeRow
	Name, Amount, Detail string
	Percent              float64
	Badges               []string
}
type placeCard struct {
	Name, Line, Amount, Count string
	Frequent, Spent           bool
}
type moment struct{ Art, Label, Date, Time, Name, Amount, Line string }
type tile struct{ ID, Art, Label, Value string }
type reportView struct {
	Origin, Backup                        string
	Title, SummaryTitle                   string
	YearIntro, Total, TotalLine, PeakLine string
	DayNote, PlaceNote                    string
	Large                                 bool
	Months                                []monthBar
	Steps                                 []dayStep
	Hours                                 []hourArc
	Rows                                  []placeRow
	Cards                                 []placeCard
	Moments                               []moment
	Tiles                                 []tile
}

func renderReport(raw []byte, year int) ([]byte, error) { return reportForSession(raw, year, "") }

func reportForSession(raw []byte, year int, origin string) ([]byte, error) {
	r, err := analysis.Analyze(raw, year)
	if err != nil {
		return nil, err
	}
	v := reportView{
		Origin:       origin,
		SummaryTitle: word("summary.title", "year", r.Year),
		Title:        word("cover.title", "year", r.Year),
		YearIntro:    word("year.eyebrow", "year", r.Year),
		Total:        money(r.TotalAmount),
		Large:        r.TotalAmount > 10000,
		Backup:       base64.StdEncoding.EncodeToString(raw),
	}
	bracket := "1500_to_5000"
	if r.TotalAmount < 1500 {
		bracket = "under_1500"
	} else if r.TotalAmount > 5000 {
		bracket = "over_5000"
	}
	v.TotalLine = word("year.total." + bracket)
	v.PeakLine = word("year.peak", "month", r.PeakMonth, "month_amount", money(r.PeakMonthAmount))
	for m := 1; m <= 12; m++ {
		amount := r.MonthlyAmount[strconv.Itoa(m)]
		v.Months = append(v.Months, monthBar{m, money(amount), word("year.chart_tooltip", "month", m, "amount", money(amount)), percentage(amount, r.PeakMonthAmount), m == r.PeakMonth, amount == 0})
	}
	v.buildDay(r)
	v.buildPlaces(r)
	v.buildMoments(r)
	v.Tiles = []tile{
		{"total", "campus-card", word("summary.labels.total"), v.Total},
		{"breakfast", "sunrise", word("day.labels.breakfast"), strconv.Itoa(r.BreakfastCount)},
		{"lunch", "sun", word("day.labels.lunch"), strconv.Itoa(r.LunchCount)},
		{"dinner", "moon", word("day.labels.dinner"), strconv.Itoa(r.DinnerCount)},
		{"max", "stack", word("summary.labels.max"), money(r.MaxMealAmount)},
		{"earliest", "alarm", word("summary.labels.earliest"), r.Earliest.Format("15:04")},
		{"peak", "bars", word("summary.labels.peak_month"), fmt.Sprintf("%02d", r.PeakMonth)},
		{"first", "calendar", word("summary.labels.first"), r.First.Format("1月2日")},
	}
	if len(v.Cards) == 2 {
		for _, card := range v.Cards {
			id, icon, value := "spent", "store", card.Amount
			if card.Frequent {
				id, icon, value = "frequent", "repeat", card.Count
			}
			v.Tiles = append(v.Tiles, tile{id, icon, word("summary.labels."+id) + " " + card.Name, value})
		}
	}
	var b bytes.Buffer
	err = pages.ExecuteTemplate(&b, "report.html", v)
	return b.Bytes(), err
}

func percentage(value, total float64) float64 {
	if total == 0 {
		return 0
	}
	return 100 * value / total
}

func (v *reportView) buildDay(r *analysis.ReportData) {
	peak, maxCount := 0, 0
	for h := 0; h < 24; h++ {
		count := r.TimeDistribution[strconv.Itoa(h)]
		if count > maxCount {
			peak, maxCount = h, count
		}
	}
	for h := 0; h < 24; h++ {
		// Leave a gap between rounded arc ends, including at midnight.
		start, end := (float64(h)+0.19)*math.Pi/12-math.Pi/2, (float64(h)+0.81)*math.Pi/12-math.Pi/2
		d := fmt.Sprintf("M %.3f %.3f A 168 168 0 0 1 %.3f %.3f", 210+168*math.Cos(start), 210+168*math.Sin(start), 210+168*math.Cos(end), 210+168*math.Sin(end))
		count := r.TimeDistribution[strconv.Itoa(h)]
		v.Hours = append(v.Hours, hourArc{d, 0.15 + 0.85*float64(count)/float64(maxCount), h, count})
	}
	for _, m := range []struct {
		key                      string
		count, limit, begin, end int
	}{
		{"breakfast", r.BreakfastCount, 30, 6, 9}, {"lunch", r.LunchCount, 60, 11, 14}, {"dinner", r.DinnerCount, 60, 17, 19},
	} {
		bucket := "some"
		if m.count == 0 {
			bucket = "zero"
		} else if m.count > m.limit {
			bucket = "many"
		}
		v.Steps = append(v.Steps, dayStep{word("day.labels." + m.key), strconv.Itoa(m.count), word("day."+m.key+"."+bucket, m.key, m.count), m.begin, m.end})
	}
	period := "late"
	switch {
	case peak <= 9:
		period = "morning"
	case peak <= 14:
		period = "noon"
	case peak <= 20:
		period = "afternoon"
	}
	v.Steps = append(v.Steps, dayStep{word("day.labels.peak_hour"), fmt.Sprintf("%02d:00", peak), word("day.peak_hour."+period, "hour", peak), peak, peak + 1})
	if r.Count < 10 {
		v.DayNote = word("day.few_records")
	}
}

func (v *reportView) buildPlaces(r *analysis.ReportData) {
	names := make([]string, 0, len(r.MerchantCount))
	for name := range r.MerchantCount {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := r.MerchantAmount[names[i]], r.MerchantAmount[names[j]]
		if a == b {
			return names[i] < names[j]
		}
		return a > b
	})
	badges := func(name string) []string {
		var tags []string
		if name == r.MostFrequentLocation {
			tags = append(tags, word("place.badge_frequent"))
		}
		if name == r.MostSpentLocation {
			tags = append(tags, word("place.badge_spent"))
		}
		return tags
	}
	row := func(name string, count int, amount float64, tags []string) placeRow {
		share := percentage(amount, r.TotalAmount)
		return placeRow{Name: name, Amount: money(amount), Detail: word("place.row_detail", "count", count, "share", fmt.Sprintf("%.1f", share)), Percent: share, Badges: tags}
	}
	otherCount, otherSum := 0, 0.0
	var nested []placeRow
	for i, name := range names {
		count, amount := r.MerchantCount[name], r.MerchantAmount[name]
		if i < 5 {
			v.Rows = append(v.Rows, row(name, count, amount, badges(name)))
			continue
		}
		otherCount += count
		otherSum += amount
		if tags := badges(name); len(tags) > 0 {
			nested = append(nested, row(name, count, amount, tags))
		}
	}
	others := row(word("place.others"), otherCount, otherSum, nil)
	others.Nested = nested
	v.Rows = append(v.Rows, others)
	card := func(key, name string) placeCard {
		if name == "班车" {
			key = "bus"
		}
		return placeCard{Name: name, Line: word("place."+key, "place", name, "count", r.MerchantCount[name], "amount", money(r.MerchantAmount[name])), Amount: money(r.MerchantAmount[name]), Count: strconv.Itoa(r.MerchantCount[name]), Frequent: name == r.MostFrequentLocation, Spent: name == r.MostSpentLocation}
	}
	frequent, spent := r.MostFrequentLocation, r.MostSpentLocation
	if frequent == spent {
		v.Cards = []placeCard{card("same_place", frequent)}
	} else {
		v.Cards = []placeCard{card("frequent", frequent), card("spent", spent)}
	}
	if r.Count < 10 {
		v.PlaceNote = word("place.few_records")
	}
}

func (v *reportView) buildMoments(r *analysis.ReportData) {
	size := "small"
	if r.MaxMealAmount >= 50 {
		size = "big"
	}
	early := "after_7"
	if r.Earliest.Hour() < 7 {
		early = "before_7"
	}
	add := func(key, art string, t time.Time, name string, amount float64, line string) {
		v.Moments = append(v.Moments, moment{art, word("moments." + key + ".label"), t.Format("1月2日"), t.Format("15:04"), name, money(amount), line})
	}
	add("first", "calendar", r.First, r.FirstMealLocation, r.FirstMealAmount, word("moments.first.line", "date", r.First.Format("1月2日"), "place", r.FirstMealLocation, "amount", money(r.FirstMealAmount)))
	add("max", "stack", r.Highest, r.MaxMealLocation, r.MaxMealAmount, word("moments.max."+size, "amount", money(r.MaxMealAmount)))
	add("earliest", "alarm", r.Earliest, r.EarliestMealLocation, r.EarliestMealAmount, word("moments.earliest."+early, "time", r.Earliest.Format("15:04")))
}
