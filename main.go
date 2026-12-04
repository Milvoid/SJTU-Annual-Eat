package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"SJTU-Annual-Eat/getdata"
)

var campusZone = time.FixedZone("Asia/Shanghai", 8*3600)

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == "cli" {
		prepareCLI()
		err = runCLI(os.Args[2:])
	} else {
		err = runWeb(os.Args[1:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func randomKey() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic("无法生成本地会话")
	}
	return hex.EncodeToString(b)
}

func openBrowser(address string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", address)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	default:
		cmd = exec.Command("xdg-open", address)
	}
	return cmd.Run()
}

func dateRange(start, end string) (time.Time, time.Time, int, error) {
	now := time.Now().In(campusZone)
	begin := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, campusZone)
	finish := now
	var err error
	if start != "" {
		begin, err = time.ParseInLocation("2006-01-02", start, campusZone)
		if err != nil {
			return begin, finish, 0, errors.New("开始日期看起来不正确")
		}
	}
	if end != "" {
		finish, err = time.ParseInLocation("2006-01-02", end, campusZone)
		if err != nil {
			return begin, finish, 0, errors.New("结束日期看起来不正确")
		}
		finish = finish.AddDate(0, 0, 1).Add(-time.Second)
		if finish.After(now) {
			finish = now
		}
	}
	if begin.After(finish) {
		return begin, finish, 0, errors.New("开始日期需要早于结束日期，且不能晚于今天")
	}
	year := 0
	if begin.Year() == finish.Year() {
		year = begin.Year()
	}
	return begin, finish, year, nil
}

func runCLI(args []string) error {
	fs := flag.NewFlagSet("cli", flag.ContinueOnError)
	input := fs.String("input", "", "从已有 JSON 生成报告")
	output := fs.String("output", "report.html", "报告保存路径")
	start := fs.String("start", "", "开始日期 YYYY-MM-DD")
	end := fs.String("end", "", "结束日期 YYYY-MM-DD")
	rawOutput := fs.String("export", "", "可选：保存原始 JSON 的路径")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var raw []byte
	var err error
	year := 0
	var dates string
	if *input != "" {
		raw, err = os.ReadFile(*input)
	} else {
		var begin, finish time.Time
		begin, finish, year, err = dateRange(*start, *end)
		if err != nil {
			return err
		}
		dates = reportDates(begin, finish)
		state := randomKey()
		var address string
		address, err = getdata.BuildAuthorizationURL(state)
		if err != nil {
			return err
		}
		if err = openBrowser(address); err != nil {
			return errors.New("无法打开浏览器，请在有桌面环境的电脑使用网页模式，或用 -input 导入数据")
		}
		fmt.Println("请在打开的浏览器中登录，然后复制跳转后的完整地址，粘贴到这里并回车：")
		line, readErr := bufio.NewReader(os.Stdin).ReadString('\n')
		if readErr != nil && strings.TrimSpace(line) == "" {
			return readErr
		}
		var code string
		code, err = getdata.ParseRedirect(line, state)
		if err != nil {
			return err
		}
		fmt.Println("正在读取消费记录……")
		raw, err = getdata.Fetch(context.Background(), code, begin.Unix(), finish.Unix())
	}
	if err != nil {
		return err
	}
	report, err := reportForSession(raw, year, "", dates)
	if err != nil {
		return err
	}
	if err = os.WriteFile(*output, report, 0600); err != nil {
		return err
	}
	if *rawOutput != "" {
		if err = os.WriteFile(*rawOutput, raw, 0600); err != nil {
			return err
		}
	}
	fmt.Println("报告已保存：", *output)
	return nil
}
