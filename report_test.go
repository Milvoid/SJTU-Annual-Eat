package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"SJTU-Annual-Eat/analysis"
)

func TestCopyBoundaries(t *testing.T) {
	for _, tc := range []struct {
		count, hour        int
		meal, line, period string
	}{
		{0, 9, "breakfast", "zero", "morning"}, {30, 10, "breakfast", "some", "noon"}, {31, 14, "breakfast", "many", "noon"},
		{60, 15, "lunch", "some", "afternoon"}, {61, 20, "lunch", "many", "afternoon"},
		{60, 21, "dinner", "some", "late"}, {61, 23, "dinner", "many", "late"},
	} {
		r := analysis.ReportData{BreakfastCount: tc.count, LunchCount: tc.count, DinnerCount: tc.count, Count: 100, TimeDistribution: map[string]int{strconv.Itoa(tc.hour): 100}}
		var v reportView
		v.buildDay(&r)
		found := false
		for _, step := range v.Steps {
			if step.Label == word("day.labels."+tc.meal) {
				found = step.Line == word("day."+tc.meal+"."+tc.line, tc.meal, tc.count)
			}
		}
		if !found || v.Steps[3].Line != word("day.peak_hour."+tc.period, "hour", tc.hour) {
			t.Errorf("meal/hour boundary: %+v", tc)
		}
	}
	for _, tc := range []struct {
		amount             float64
		clock, size, early string
	}{
		{49.99, "06:59", "small", "before_7"}, {50, "07:00", "big", "after_7"},
	} {
		var v reportView
		at, _ := time.Parse("15:04", tc.clock)
		v.buildMoments(&analysis.ReportData{MaxMealAmount: tc.amount, Earliest: at})
		if v.Moments[1].Line != word("moments.max."+tc.size, "amount", money(tc.amount)) || v.Moments[2].Line != word("moments.earliest."+tc.early, "time", tc.clock) {
			t.Errorf("moment boundary: %+v", tc)
		}
	}
}

type remoteFunc func(*http.Request) (*http.Response, error)

func (f remoteFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWebFetchStreamsStagesThenPublishes(t *testing.T) {
	// Observe the stream from inside the fake school transport, before either response returns.
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	w := httptest.NewRecorder()
	http.DefaultTransport = remoteFunc(func(r *http.Request) (*http.Response, error) {
		body := ""
		switch r.URL.Host {
		case "jaccount.sjtu.edu.cn":
			if !strings.Contains(w.Body.String(), "progress_auth") || strings.Contains(w.Body.String(), "progress_fetch") {
				t.Fatal("login stage out of order")
			}
			body = `{"access_token":"fixture"}`
		case "api.sjtu.edu.cn":
			if !strings.Contains(w.Body.String(), "progress_fetch") || strings.Contains(w.Body.String(), "progress_build") {
				t.Fatal("transaction stage out of order")
			}
			body = `{"entities":[{"merchant":"A","amount":-2,"payTime":1740888000}]}`
		default:
			t.Fatalf("unexpected host %s", r.URL.Host)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	s := webSession{state: "fixture"}
	req := httptest.NewRequest("POST", "/fetch", strings.NewReader(`{"Address":"https://net.sjtu.edu.cn/?state=fixture&code=fixture"}`))
	s.generate(w, req, "fetch")
	var events []string
	decoder := json.NewDecoder(w.Body)
	for {
		var event map[string]string
		err := decoder.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event["progress"]+event["result"])
	}
	if strings.Join(events, ",") != "progress_auth,progress_fetch,progress_build,ready" || !bytes.Contains(s.report, []byte(`id="summary"`)) || s.state != "" || s.busy {
		t.Fatal("incomplete report flow", events)
	}
}

func TestMerchantRowsAgreeAcrossChapters(t *testing.T) {
	for _, tc := range []struct {
		name   string
		spend  int
		merged bool
	}{
		{"one leader", 1, true},
		{"different leaders", 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A is visited twice. B's single purchase determines who leads by amount.
			raw := []byte(`{"entities":[
				{"merchant":"A","amount":-4,"payTime":1740888000},
				{"merchant":"A","amount":-4,"payTime":1740974400},
				{"merchant":"B","amount":-` + strconv.Itoa(tc.spend) + `,"payTime":1741060800}
			]}`)
			report, err := renderReport(raw, 2025)
			if err != nil {
				t.Fatal(err)
			}
			for marker, want := range map[string]bool{
				`<article class="place-detail shared-place">`: tc.merged,
				` data-metric="merchant"`:                     tc.merged,
				` data-metric="frequent"`:                     !tc.merged,
				` data-metric="spent"`:                        !tc.merged,
			} {
				if bytes.Contains(report, []byte(marker)) != want {
					t.Errorf("expected %q present=%t", marker, want)
				}
			}
		})
	}
}

func TestPeakLightUsesSceneHours(t *testing.T) {
	for _, tc := range []struct {
		hour  int
		scene string
	}{
		{4, "night"}, {5, "morning"}, {9, "morning"}, {10, "noon"},
		{14, "noon"}, {15, "dusk"}, {18, "dusk"}, {19, "night"},
	} {
		var view reportView
		view.buildDay(&analysis.ReportData{TimeDistribution: map[string]int{strconv.Itoa(tc.hour): 1}})
		if view.PeakScene != tc.scene {
			t.Errorf("peak at %02d: got %s, want %s", tc.hour, view.PeakScene, tc.scene)
		}
	}
}
