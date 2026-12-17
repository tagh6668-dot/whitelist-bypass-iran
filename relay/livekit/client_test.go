package livekit

import (
	"net/url"
	"testing"
)

func TestBuildRTCURL(t *testing.T) {
	tests := []struct {
		name      string
		serverURL string
		wantHost  string
		wantPath  string
		wantSchm  string
	}{
		{
			name:      "root path empty",
			serverURL: "wss://meet-gwbm7.ble.ir",
			wantHost:  "meet-gwbm7.ble.ir",
			wantPath:  "/rtc",
			wantSchm:  "wss",
		},
		{
			name:      "root path slash",
			serverURL: "wss://meet-gwbm7.ble.ir/",
			wantHost:  "meet-gwbm7.ble.ir",
			wantPath:  "/rtc",
			wantSchm:  "wss",
		},
		{
			name:      "prefixed path ins1",
			serverURL: "wss://meet-em7.bale.ai/ins1",
			wantHost:  "meet-em7.bale.ai",
			wantPath:  "/ins1/rtc",
			wantSchm:  "wss",
		},
		{
			name:      "prefixed path ins2 trailing slash",
			serverURL: "wss://meet-em7.bale.ai/ins2/",
			wantHost:  "meet-em7.bale.ai",
			wantPath:  "/ins2/rtc",
			wantSchm:  "wss",
		},
		{
			name:      "already has rtc suffix",
			serverURL: "wss://meet-em7.bale.ai/ins1/rtc",
			wantHost:  "meet-em7.bale.ai",
			wantPath:  "/ins1/rtc",
			wantSchm:  "wss",
		},
		{
			name:      "https scheme converted to wss",
			serverURL: "https://meet-em7.bale.ai/ins1",
			wantHost:  "meet-em7.bale.ai",
			wantPath:  "/ins1/rtc",
			wantSchm:  "wss",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildRTCURL(tc.serverURL, "tok123")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			u, err := url.Parse(got)
			if err != nil {
				t.Fatalf("parse result: %v", err)
			}
			if u.Scheme != tc.wantSchm {
				t.Errorf("scheme = %q, want %q", u.Scheme, tc.wantSchm)
			}
			if u.Host != tc.wantHost {
				t.Errorf("host = %q, want %q", u.Host, tc.wantHost)
			}
			if u.Path != tc.wantPath {
				t.Errorf("path = %q, want %q", u.Path, tc.wantPath)
			}
			if q := u.Query().Get("access_token"); q != "tok123" {
				t.Errorf("access_token = %q, want tok123", q)
			}
			if q := u.Query().Get("protocol"); q != ProtocolVersion {
				t.Errorf("protocol = %q, want %q", q, ProtocolVersion)
			}
		})
	}
}
