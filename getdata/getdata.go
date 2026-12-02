package getdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	authorizationURL = "https://jaccount.sjtu.edu.cn/oauth2/authorize"
	apiURL           = "https://api.sjtu.edu.cn/v1/unicode/transactions"
	tokenURL         = "https://jaccount.sjtu.edu.cn/oauth2/token"
	redirectURI      = "https://net.sjtu.edu.cn"
)

// Injected only when building; never store real credentials in source.
var clientID = ""
var clientSecret = ""
var client = &http.Client{Timeout: 90 * time.Second}

func BuildAuthorizationURL(state string) (string, error) {
	if clientID == "" || clientSecret == "" {
		return "", errors.New("这个版本尚未配置登录，请使用已配置的构建，或导入已有数据")
	}
	q := url.Values{"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirectURI}, "scope": {""}, "state": {state}}
	return authorizationURL + "?" + q.Encode(), nil
}

func ParseRedirect(raw, state string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host != "net.sjtu.edu.cn" || u.User != nil || (u.Path != "" && u.Path != "/") {
		return "", errors.New("复制的好像不是跳转后的地址，请复制登录后地址栏中的完整链接")
	}
	if u.Query().Get("error") != "" {
		return "", errors.New("这次登录没有完成，请重新用 jAccount 登录")
	}
	code := u.Query().Get("code")
	if code == "" {
		return "", errors.New("地址里还没有授权码，请等登录完成后再复制一次")
	}
	if state == "" || u.Query().Get("state") != state {
		return "", errors.New("这个地址不属于本次登录，请回到第一步重新登录")
	}
	return code, nil
}

func Fetch(ctx context.Context, code string, begin, end int64) ([]byte, error) {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirectURI}}
	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, errors.New("无法创建登录请求")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(clientID, clientSecret)
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("暂时连接不上 jAccount，请检查网络后重新登录")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("登录凭证未被接受（%d），请重新登录后复制新地址", resp.StatusCode)
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if json.NewDecoder(resp.Body).Decode(&token) != nil || token.AccessToken == "" {
		return nil, errors.New("未能取得登录凭证，请重新登录")
	}
	q := url.Values{"access_token": {token.AccessToken}, "channel": {""}, "start": {"0"}, "beginDate": {strconv.FormatInt(begin, 10)}, "endDate": {strconv.FormatInt(end, 10)}, "status": {""}}
	req, err = http.NewRequestWithContext(ctx, "GET", apiURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, errors.New("无法创建消费查询")
	}
	resp2, err := client.Do(req)
	if err != nil {
		return nil, errors.New("暂时无法读取消费记录，请检查网络后重试")
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("消费服务暂时没有响应（%d），请稍后重试", resp2.StatusCode)
	}
	var raw json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp2.Body, 32<<20)).Decode(&raw); err != nil {
		return nil, errors.New("消费记录格式不正确或数据过大，请缩短日期范围后重试")
	}
	var status struct {
		Errno int `json:"errno"`
	}
	if json.Unmarshal(raw, &status) != nil {
		return nil, errors.New("消费服务返回了无法识别的数据")
	}
	if status.Errno != 0 {
		return nil, fmt.Errorf("消费服务返回错误（%d），请稍后重试", status.Errno)
	}
	return raw, nil
}
