package analysis

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type eatResponse struct {
	Entities []eatEntity `json:"entities"`
	Errno    int         `json:"errno"`
	Error    string      `json:"error"`
}

type eatEntity struct {
	Merchant  string  `json:"merchant"`
	Amount    float64 `json:"amount"`
	OrderTime int64   `json:"orderTime"`
	PayTime   int64   `json:"payTime"`
}

type ReportData struct {
	Count                    int
	MerchantCount            map[string]int
	First, Highest, Earliest time.Time
	Last                     time.Time
	Year                     int
	TotalAmount              float64
	FirstMealLocation        string
	FirstMealTime            string
	FirstMealAmount          float64
	MaxMealLocation          string
	MaxMealTime              string
	MaxMealAmount            float64
	MostFrequentLocation     string
	MostFrequentCount        int
	MostFrequentAmount       float64
	MostSpentLocation        string
	MostSpentAmount          float64
	MostSpentCount           int
	BreakfastCount           int
	LunchCount               int
	DinnerCount              int
	EarliestMealLocation     string
	EarliestMealTime         string
	EarliestMealAmount       float64
	PeakMonth                int
	PeakMonthAmount          float64
	ReportJSON               template.JS
	MerchantAmount           map[string]float64
	MonthlyAmount            map[string]float64
	HourlyAmount             [24]float64
	TimeDistribution         map[string]int
}

type chartData struct {
	MerchantAmount   map[string]float64 `json:"MerchantAmount"`
	MonthlyAmount    map[string]float64 `json:"MonthlyAmount"`
	HourlyAmount     [24]float64        `json:"HourlyAmount"`
	TimeDistribution map[string]int     `json:"TimeDistribution"`
}

var (
	// 与 Python 版保持一致的过滤关键词（去掉车牌号，改为归类为“班车”）
	filterPatterns = []string{
		"电瓶车", "游泳", "核减", "浴室", "教材科", "校医院", "充值", "充电桩",
	}
	filterRegex *regexp.Regexp
	plateRegex  = regexp.MustCompile(`(?i)^沪[0-9A-Z]{4,7}(?:[（(][^（）()]*[）)])?$`)
	cstZone     = time.FixedZone("CST", 8*3600)
)

func init() {
	filterRegex = regexp.MustCompile(strings.Join(filterPatterns, "|"))
}

// Render generates an offline report in memory. A zero year infers the dominant year.
func Render(raw, tplContent []byte, year int) ([]byte, error) {
	report, err := Analyze(raw, year)
	if err != nil {
		return nil, err
	}
	tpl, err := template.New("report").Parse(string(tplContent))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, report); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

var ErrEmpty = errors.New("这段时间还没有可用于报告的消费记录")

func Analyze(raw []byte, year int) (*ReportData, error) {
	records, err := decodeEatData(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, ErrEmpty
	}
	report, err := buildReport(records)
	if err != nil {
		return nil, err
	}
	if year != 0 {
		report.Year = year
	}
	return report, nil
}

func GenerateReport(eatPath string, tplContent []byte, outPath string) (string, error) {
	raw, err := os.ReadFile(eatPath)
	if err != nil {
		return "", err
	}
	report, err := Render(raw, tplContent, 0)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, report, 0600); err != nil {
		return "", err
	}
	return outPath, nil
}

func decodeEatData(r io.Reader) ([]eatEntity, error) {
	var resp eatResponse
	if err := json.NewDecoder(r).Decode(&resp); err != nil {
		return nil, fmt.Errorf("解析 JSON 失败: %w", err)
	}
	if resp.Errno != 0 {
		return nil, fmt.Errorf("数据返回错误，errno=%d", resp.Errno)
	}

	if resp.Entities == nil {
		return nil, errors.New("缺少消费记录列表")
	}
	var records []eatEntity
	for _, e := range resp.Entities {
		adjAmount := math.Round(-e.Amount*100) / 100 // 与 Python 相同：乘 -1，保留 2 位
		if adjAmount < 0 {
			continue
		}
		merchant := normalizeMerchant(e.Merchant)
		if filterRegex.MatchString(merchant) {
			continue
		}
		// 只保留有效时间
		if e.PayTime == 0 {
			continue
		}
		records = append(records, eatEntity{
			Merchant:  merchant,
			Amount:    adjAmount,
			OrderTime: e.OrderTime,
			PayTime:   e.PayTime,
		})
	}
	return records, nil
}

func buildReport(records []eatEntity) (*ReportData, error) {
	sort.Slice(records, func(i, j int) bool {
		return records[i].PayTime < records[j].PayTime
	})

	var (
		totalAmount float64
		year        = inferYear(records)
	)

	merchantCount := map[string]int{}
	merchantAmount := map[string]float64{}
	monthAmount := map[string]float64{}
	var hourlyAmount [24]float64
	hourCount := map[string]int{}

	var (
		first = records[0]
		max   = records[0]
	)

	// 按日期记录当天最早的一次消费
	dayEarliest := map[string]eatEntity{}

	for _, r := range records {
		t := time.Unix(r.PayTime, 0).In(cstZone)
		totalAmount = math.Round((totalAmount+r.Amount)*100) / 100

		merchantCount[r.Merchant]++
		merchantAmount[r.Merchant] = math.Round((merchantAmount[r.Merchant]+r.Amount)*100) / 100

		monthKey := fmt.Sprintf("%d", int(t.Month()))
		monthAmount[monthKey] = math.Round((monthAmount[monthKey]+r.Amount)*100) / 100

		hour := t.Hour()
		hourCount[strconv.Itoa(hour)]++
		hourlyAmount[hour] = math.Round((hourlyAmount[hour]+r.Amount)*100) / 100

		dayKey := t.Format("2006-01-02")
		if prev, ok := dayEarliest[dayKey]; !ok || r.PayTime < prev.PayTime {
			dayEarliest[dayKey] = r
		}

		if r.Amount > max.Amount {
			max = r
		}
	}

	for m := 1; m <= 12; m++ {
		key := fmt.Sprintf("%d", m)
		if _, ok := monthAmount[key]; !ok {
			monthAmount[key] = 0
		}
	}
	for h := 0; h < 24; h++ {
		key := fmt.Sprintf("%d", h)
		if _, ok := hourCount[key]; !ok {
			hourCount[key] = 0
		}
	}

	// 第一笔消费（按时间最早）
	firstTime := time.Unix(first.PayTime, 0).In(cstZone)
	firstFormatted := formatCN(firstTime)

	maxTime := time.Unix(max.PayTime, 0).In(cstZone)

	// 最常光顾
	mostFrequentLoc, mostFreqCount := maxCount(merchantCount)
	mostFrequentAmount := merchantAmount[mostFrequentLoc]

	// 消费最多的地点（按金额）
	mostSpentLoc, mostSpentAmt := maxAmount(merchantAmount)
	mostSpentCount := merchantCount[mostSpentLoc]

	// 早/午/晚餐次数
	bk, lunch, dinner := mealBuckets(records)

	// 最早的一餐（按一天中的时间）
	earliest := earliestMeal(dayEarliest)
	earliestTime := time.Unix(earliest.PayTime, 0).In(cstZone)

	// 月度消费最高
	peakMonth, peakAmount := maxAmount(monthAmount)

	chart := chartData{
		MerchantAmount:   merchantAmount,
		MonthlyAmount:    monthAmount,
		TimeDistribution: hourCount,
		HourlyAmount:     hourlyAmount,
	}
	reportJSON, _ := json.Marshal(chart)

	return &ReportData{
		Year: year, Count: len(records), MerchantCount: merchantCount, First: firstTime, Last: time.Unix(records[len(records)-1].PayTime, 0).In(cstZone), Highest: maxTime, Earliest: earliestTime,
		TotalAmount:          totalAmount,
		FirstMealLocation:    first.Merchant,
		FirstMealTime:        firstFormatted,
		FirstMealAmount:      first.Amount,
		MaxMealLocation:      max.Merchant,
		MaxMealTime:          formatCN(maxTime),
		MaxMealAmount:        max.Amount,
		MostFrequentLocation: mostFrequentLoc,
		MostFrequentCount:    mostFreqCount,
		MostFrequentAmount:   mostFrequentAmount,
		MostSpentLocation:    mostSpentLoc,
		MostSpentAmount:      mostSpentAmt,
		MostSpentCount:       mostSpentCount,
		BreakfastCount:       bk,
		LunchCount:           lunch,
		DinnerCount:          dinner,
		EarliestMealLocation: earliest.Merchant,
		EarliestMealTime:     formatCN(earliestTime),
		EarliestMealAmount:   earliest.Amount,
		PeakMonth:            toInt(peakMonth),
		PeakMonthAmount:      peakAmount,
		ReportJSON:           template.JS(string(reportJSON)),
		MerchantAmount:       merchantAmount,
		MonthlyAmount:        monthAmount,
		TimeDistribution:     hourCount,
		HourlyAmount:         hourlyAmount,
	}, nil
}

func formatCN(t time.Time) string {
	return t.Format("1月2日15时04分")
}

func maxCount(m map[string]int) (key string, count int) {
	for k, v := range m {
		if v > count || v == count && (key == "" || k < key) {
			key, count = k, v
		}
	}
	return
}

func maxAmount(m map[string]float64) (key string, amount float64) {
	for k, v := range m {
		if v > amount || v == amount && (key == "" || k < key) {
			key, amount = k, v
		}
	}
	return
}

func mealBuckets(records []eatEntity) (breakfast, lunch, dinner int) {
	for _, r := range records {
		h := time.Unix(r.PayTime, 0).In(cstZone).Hour()
		switch {
		case h >= 6 && h < 9:
			breakfast++
		case h >= 11 && h < 14:
			lunch++
		case h >= 17 && h < 19:
			dinner++
		}
	}
	return
}

func earliestMeal(dayEarliest map[string]eatEntity) eatEntity {
	var (
		earliest eatEntity
		set      bool
	)
	for _, r := range dayEarliest {
		t := time.Unix(r.PayTime, 0).In(cstZone)
		seconds := t.Hour()*3600 + t.Minute()*60 + t.Second()
		if !set {
			earliest = r
			set = true
			continue
		}
		prev := time.Unix(earliest.PayTime, 0).In(cstZone)
		prevSeconds := prev.Hour()*3600 + prev.Minute()*60 + prev.Second()
		if seconds < prevSeconds {
			earliest = r
		} else if seconds == prevSeconds && r.PayTime < earliest.PayTime {
			earliest = r
		}
	}
	return earliest
}

func toInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func normalizeMerchant(name string) string {
	if plateRegex.MatchString(strings.TrimSpace(name)) {
		return "班车"
	}
	return name
}

// Ties prefer the newer year, so spillover from late December does not label the report.
func inferYear(records []eatEntity) int {
	counts := map[int]int{}
	year, best := 0, 0
	for _, r := range records {
		counts[time.Unix(r.PayTime, 0).In(cstZone).Year()]++
	}
	for y, n := range counts {
		if n > best || n == best && y > year {
			year, best = y, n
		}
	}
	return year
}
