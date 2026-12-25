package analysis

import (
	"strings"
	"testing"
	"time"
)

func TestFilterAndNormalize(t *testing.T) {
	raw := `{"errno":0,"entities":[
 {"merchant":"新能源汽车充电桩平台","amount":-20,"payTime":1735819200},
 {"merchant":"充值","amount":-50,"payTime":1735819200},
 {"merchant":"食堂退款","amount":5,"payTime":1735819200},
 {"merchant":"食堂","amount":-12.345,"payTime":1735819200},
 {"merchant":"沪BD5167（张江）","amount":-4,"payTime":1735819200},
 {"merchant":"无效时间","amount":-5,"payTime":0}]}`
	rows, err := decodeEatData(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("want 2 records, got %d", len(rows))
	}
	if rows[0].Amount != 12.35 || rows[1].Merchant != "班车" {
		t.Fatalf("unexpected records: %+v", rows)
	}
}

func TestPlateNormalization(t *testing.T) {
	for _, name := range []string{"沪BD5167（张江）", "沪BD5167(张江)", " 沪BD5167 ", "沪bd5167"} {
		if got := normalizeMerchant(name); got != "班车" {
			t.Errorf("%q: got %q", name, got)
		}
	}
	for _, name := range []string{"沪上食堂", "沪BD5167商店"} {
		if got := normalizeMerchant(name); got != name {
			t.Errorf("incorrectly normalized %q", name)
		}
	}
}

func TestDominantYear(t *testing.T) {
	stamp := func(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 12, 0, 0, 0, cstZone).Unix() }
	rows := []eatEntity{{PayTime: stamp(2024, 12, 30), Amount: 1}, {PayTime: stamp(2025, 1, 2), Amount: 2}, {PayTime: stamp(2025, 2, 3), Amount: 3}}
	report, err := buildReport(rows)
	if err != nil {
		t.Fatal(err)
	}
	if report.Year != 2025 || report.TotalAmount != 6 {
		t.Fatalf("year=%d total=%v", report.Year, report.TotalAmount)
	}
	if got := inferYear(rows[:2]); got != 2025 {
		t.Fatalf("year tie: %d", got)
	}
	raw := []byte(`{"entities":[{"merchant":"食堂","amount":-12,"payTime":1735819200}]}`)
	out, err := Render(raw, []byte(`{{.Year}}`), 2026)
	if err != nil || string(out) != "2026" {
		t.Fatalf("selected year override: %s %v", out, err)
	}
}

func TestHourlyAmountBeijing(t *testing.T) {
	// At 16:00 UTC the payment belongs to the next Beijing day.
	midnight := time.Date(2026, 1, 1, 16, 0, 0, 0, time.UTC).Unix()
	report, err := buildReport([]eatEntity{
		{Merchant: "A", PayTime: midnight - 1, Amount: 23.75},
		{Merchant: "B", PayTime: midnight, Amount: 0.1},
		{Merchant: "A", PayTime: midnight + 3599, Amount: 0.2},
		{Merchant: "B", PayTime: midnight + 3600, Amount: 2.05},
		{Merchant: "B", PayTime: midnight + 86400, Amount: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := [24]float64{0: 1.30, 1: 2.05, 23: 23.75}
	if report.HourlyAmount != want {
		t.Fatalf("hourly amounts = %v, want %v", report.HourlyAmount, want)
	}
	if report.TimeDistribution["0"] != 3 || report.TimeDistribution["23"] != 1 {
		t.Fatalf("unexpected ring counts: %v", report.TimeDistribution)
	}
}
