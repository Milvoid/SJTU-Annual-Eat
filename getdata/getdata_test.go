package getdata

import "testing"

func TestParseRedirect(t *testing.T) {
	good := "https://net.sjtu.edu.cn/?code=fake-code&state=test-state"
	code, err := ParseRedirect(good, "test-state")
	if err != nil || code != "fake-code" {
		t.Fatalf("parse failed: %v", err)
	}
	for _, raw := range []string{"hello", "https://net.sjtu.edu.cn/", "https://evil.example/?code=fake&state=test-state", "https://net.sjtu.edu.cn/?code=fake&state=wrong", "https://net.sjtu.edu.cn/?error=denied&state=test-state"} {
		if _, err := ParseRedirect(raw, "test-state"); err == nil {
			t.Errorf("accepted invalid redirect %q", raw)
		}
	}
}
