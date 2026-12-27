package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStationParsing(t *testing.T) {
	a := stations("Station 01:02:03:04:05:06 (on wlan0)\n signal: -52 dBm\n authorized: yes\n tx failed: 3\n tx bitrate: 19.5 MBit/s MCS 2\n inactive time: 234 ms\n connected time: 5 seconds\nStation aa:bb:cc:dd:ee:ff (on wlan0)")
	if len(a) != 2 || a[0].ID != "终端 0506" || a[0].Signal != -52 || a[0].Tx != 19.5 || !a[0].Authorized || a[1].Authorized {
		t.Fatal(a)
	}
	if rates(1010000, 10000, 5) != 1.6 || rates(0, 200, 2) != 0 {
		t.Fatal("rate")
	}
	rows := parseEvents("1798375216.946785 host wpa_supplicant[319]: wlan0: AP-STA-DISCONNECTED 01:02:03:04:05:06")
	if len(rows) != 1 || rows[0].Text != "终端 0506 已断开" {
		t.Fatal(rows)
	}
}
func TestRadioAlert(t *testing.T) {
	client := []station{{ID: "A", Authorized: true, Tx: 1, Idle: 150000, Signal: -40}}
	low := map[string]int{}
	for i := 0; i < 5; i++ {
		if _, msg := diagnose(point{Down: 1}, client, nil, low); msg != "" {
			t.Fatal("idle", msg)
		}
	}
	client[0].Idle = 500
	for i := 1; i <= 3; i++ {
		_, msg := diagnose(point{Down: 1}, client, nil, low)
		if (msg != "") != (i == 3) {
			t.Fatal(i, msg)
		}
	}
	client[0].Failed = 14
	p, msg := diagnose(point{}, client, []station{{ID: "A", Failed: 9}}, low)
	if p.Fail != 5 || !strings.Contains(msg, "失败") {
		t.Fatal(p, msg)
	}
}
func TestRestartGuards(t *testing.T) {
	w := wifiMonitor{}
	for _, code := range []int{400, 409, 429} {
		req := httptest.NewRequest("POST", "/_410/radio", nil)
		if code != 400 {
			req.Header.Set("X-Wifi-Restart", "confirm")
		}
		if code == 429 {
			w.until = time.Now().Add(time.Minute)
		}
		out := httptest.NewRecorder()
		w.serve(out, req)
		if out.Code != code {
			t.Fatal(out.Code)
		}
	}
}
