package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type station struct {
	ID                            string
	Signal, Failed, Seconds, Idle int64
	Tx, Rx                        float64
	Authorized                    bool
}
type point struct {
	At       int64
	Down, Up float64
	Fail     int64
	Clients  int
}
type event struct {
	At   int64
	Text string
}
type radio struct {
	SSID, Mode, PowerSave, Warning, Restart string
	Channel                                 int
	Power                                   float64
	Stations                                []station
	Points                                  []point
	Events                                  []event
	NextRestart                             int64
}
type wifiMonitor struct {
	sync.Mutex
	data           radio
	manual, system []event
	restarting     bool
	until          time.Time
}

var wifi wifiMonitor

func label(mac string) string {
	a := strings.Split(mac, ":")
	if len(a) != 6 {
		return "终端"
	}
	return "终端 " + strings.ToUpper(a[4]+a[5])
}
func number(line string) float64 {
	f := strings.Fields(line)
	if len(f) == 0 {
		return 0
	}
	v, e := strconv.ParseFloat(f[0], 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}
func stations(text string) []station {
	st := []station{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Station ") {
			st = append(st, station{ID: label(strings.Fields(line)[1]), Idle: -1})
			continue
		}
		if len(st) == 0 {
			continue
		}
		c := &st[len(st)-1]
		k, v, _ := strings.Cut(line, ":")
		i := int64(number(v))
		switch k {
		case "signal":
			c.Signal = i
		case "tx failed":
			c.Failed = i
		case "tx bitrate":
			c.Tx = number(v)
		case "rx bitrate":
			c.Rx = number(v)
		case "connected time":
			c.Seconds = i
		case "inactive time":
			c.Idle = i
		case "authorized":
			c.Authorized = strings.TrimSpace(v) == "yes"
		}
	}
	return st
}
func parseEvents(text string) []event {
	var rows []event
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		at := int64(number(f[0]))
		if at <= 0 {
			continue
		}
		for i, v := range f {
			var msg string
			switch v {
			case "AP-STA-CONNECTED", "AP-STA-DISCONNECTED":
				if i+1 >= len(f) {
					continue
				}
				msg = label(f[i+1]) + " 已连接"
				if v == "AP-STA-DISCONNECTED" {
					msg = label(f[i+1]) + " 已断开"
				}
			case "AP-ENABLED":
				msg = "热点已开启"
			case "AP-DISABLED":
				msg = "热点已关闭"
			case "CTRL-EVENT-DISCONNECTED":
				msg = "无线接口断开"
			}
			if msg != "" {
				rows = append(rows, event{at, msg})
				break
			}
		}
	}
	return rows
}
func traffic() (int64, int64, bool) {
	read := func(name string) (int64, error) {
		b, e := os.ReadFile("/sys/class/net/wlan0/statistics/" + name + "_bytes")
		if e != nil {
			return 0, e
		}
		return strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	}
	tx, a := read("tx")
	rx, b := read("rx")
	return tx, rx, a == nil && b == nil
}
func rates(v, old int64, seconds float64) float64 {
	if seconds <= 0 || v <= old {
		return 0
	}
	return math.Round(float64(v-old)*8/seconds/1000) / 1000
}
func diagnose(p point, clients []station, old []station, low map[string]int) (point, string) {
	next := map[string]int{}
	warning := ""
	for _, c := range clients {
		if !c.Authorized {
			if c.Seconds >= 15 {
				warning = c.ID + " 长时间未完成认证"
			}
			continue
		}
		p.Clients++
		for _, v := range old {
			if c.ID == v.ID && c.Seconds >= v.Seconds {
				p.Fail += max(0, c.Failed-v.Failed)
				break
			}
		}
		if c.Signal < -75 {
			warning = c.ID + " 信号较弱"
		}
		if c.Tx > 0 && c.Tx <= 2 && c.Idle >= 0 && c.Idle < 3000 && p.Down >= 0.05 {
			next[c.ID] = low[c.ID] + 1
			if next[c.ID] >= 3 {
				warning = c.ID + " 活跃传输时连续低速，请检查重传和干扰"
			}
		}
	}
	clear(low)
	for k, v := range next {
		low[k] = v
	}
	if p.Fail >= 5 {
		warning = fmt.Sprintf("本次采样新增 %d 次发送失败", p.Fail)
	}
	return p, warning
}
func (w *wifiMonitor) note(at int64, msg string) {
	w.manual = append([]event{{at, msg}}, w.manual...)
	if len(w.manual) > 40 {
		w.manual = w.manual[:40]
	}
}
func (w *wifiMonitor) poll() {
	var last time.Time
	var tx, rx int64
	var valid bool
	low := map[string]int{}
	var power string
	for seq := 0; ; seq++ {
		info, err := run("iw", "dev", "wlan0", "info")
		now := time.Now()
		r := radio{PowerSave: power}
		for _, line := range strings.Split(info, "\n") {
			k, v, _ := strings.Cut(strings.TrimSpace(line), " ")
			switch k {
			case "ssid":
				r.SSID = v
			case "type":
				r.Mode = v
			case "channel":
				r.Channel = int(number(v))
			case "txpower":
				r.Power = number(v)
			}
		}
		if seq%3 == 0 {
			ps, _ := run("iw", "dev", "wlan0", "get", "power_save")
			_, v, _ := strings.Cut(ps, ":")
			power = strings.TrimSpace(v)
			r.PowerSave = power
			logs, e := run("journalctl", "-b", "-u", "wpa_supplicant", "-n", "60", "-o", "short-unix", "--no-pager", "-g", "wlan0: (AP-STA-|AP-ENABLED|AP-DISABLED)")
			if e == nil {
				w.Lock()
				w.system = parseEvents(logs)
				w.Unlock()
			}
		}
		dump, se := run("iw", "dev", "wlan0", "station", "dump")
		r.Stations = stations(dump)
		p := point{At: now.Unix()}
		a, b, ok := traffic()
		if valid && ok {
			p.Down = rates(a, tx, now.Sub(last).Seconds())
			p.Up = rates(b, rx, now.Sub(last).Seconds())
		}
		valid = ok
		tx = a
		rx = b
		last = now
		w.Lock()
		prev := w.data
		p, r.Warning = diagnose(p, r.Stations, prev.Stations, low)
		switch {
		case err != nil:
			r.Warning = "无法读取 wlan0，热点可能已离线"
		case r.Mode != "AP":
			r.Warning = "当前未处于热点模式"
		case se != nil || !ok:
			r.Warning = "无线统计暂不可用"
		}
		if r.Warning != prev.Warning && r.Warning != "" {
			w.note(p.At, r.Warning)
		}
		if r.Warning == "" && prev.Warning != "" {
			w.note(p.At, "上一条实时告警已解除")
		}
		r.Points = append(prev.Points, p)
		if len(r.Points) > 360 {
			r.Points = r.Points[1:]
		}
		r.Restart = prev.Restart
		w.data = r
		w.Unlock()
		time.Sleep(5 * time.Second)
	}
}
func (w *wifiMonitor) restart() {
	time.Sleep(1200 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "/opt/flow410/restart-wifi.sh")
	cmd.Stderr = os.Stderr
	e := cmd.Run()
	w.Lock()
	defer w.Unlock()
	w.restarting = false
	w.data.Restart = "无线接口已恢复 AP 模式，请确认终端重连"
	if e != nil {
		w.data.Restart = "重启未完成，请用 USB 查看热点配置"
	}
	w.note(time.Now().Unix(), w.data.Restart)
}
func (w *wifiMonitor) serve(out http.ResponseWriter, req *http.Request) {
	w.Lock()
	defer w.Unlock()
	if req.Method == http.MethodPost {
		if req.Header.Get("X-Wifi-Restart") != "confirm" {
			http.Error(out, "需要确认", 400)
			return
		}
		if w.restarting || time.Now().Before(w.until) {
			http.Error(out, "操作冷却中", 429)
			return
		}
		if w.data.Mode != "AP" {
			http.Error(out, "仅在热点模式下允许重启", 409)
			return
		}
		w.restarting = true
		w.until = time.Now().Add(2 * time.Minute)
		w.data.Restart = "正在重启无线模块"
		w.note(time.Now().Unix(), w.data.Restart)
		go w.restart()
	}
	r := w.data
	r.NextRestart = max(0, int64(time.Until(w.until).Seconds()+0.99))
	r.Events = append(append([]event{}, w.manual...), w.system...)
	sort.SliceStable(r.Events, func(i, j int) bool { return r.Events[i].At > r.Events[j].At })
	out.Header().Set("Content-Type", "application/json")
	json.NewEncoder(out).Encode(r)
}
