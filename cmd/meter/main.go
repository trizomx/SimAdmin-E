package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const file = "usage.json"
const chain = "FLOW410"

var tools = []string{"iptables", "ip6tables"}
var mu sync.Mutex

type Plan struct {
	Limit, Offset, Cap int64
	Rollover           bool
	Priority           string
	Day, Warn          int
	Enabled            bool
}
type State struct {
	Ledger
	Today string
	Plan
	Since, Next, Period, Boot string
	RX, TX                    int64
	Raw                       [4]int64
	Blocked                   bool
	Error                     string
}

var s State
var lastSave time.Time
var dirty bool
var zone = time.FixedZone("CST", 8*3600)

func cycle(t time.Time, d int) (string, string) {
	t = t.In(zone)
	a := time.Date(t.Year(), t.Month(), d, 0, 0, 0, 0, zone)
	if t.Before(a) {
		a = a.AddDate(0, -1, 0)
	}
	return a.Format("2006-01-02"), a.AddDate(0, 1, 0).Format("2006-01-02")
}
func (p Plan) valid() bool {
	return p.Cap >= 0 && p.Cap <= maxBytes && (p.Priority == "" || p.Priority == "expiry" || p.Priority == "base" || p.Priority == "packs") && p.Day >= 1 && p.Day <= 28 && p.Warn >= 1 && p.Warn <= 100 && p.Limit >= 0 && p.Limit <= 1000000000000000 && p.Offset >= 0 && p.Offset <= 1000000000000000 && (!p.Enabled || p.Limit > 0)
}
func (x *State) update(t time.Time, boot string, raw [4]int64) {
	x.Today = t.In(zone).Format(time.DateOnly)
	period, next := cycle(t, x.Day)
	if x.Period != "" && period > x.Period {
		x.closePeriod(period)
		x.RX = 0
		x.TX = 0
		x.Offset = 0
		x.Since = period + " 00:00"
	}
	if x.Period == "" || period >= x.Period {
		x.Period = period
		x.Next = next
	}
	var rx, tx int64
	for i, n := range raw {
		delta := n
		if boot == x.Boot && n >= x.Raw[i] {
			delta -= x.Raw[i]
		}
		if i%2 == 0 {
			rx += delta
		} else {
			tx += delta
		}
	}
	if !x.Blocked {
		x.allocate(rx+tx, x.Today)
		x.RX += rx
		x.TX += tx
	}
	x.Boot = boot
	x.Raw = raw
}
func (x State) over() bool { return x.Enabled && x.Limit > 0 && x.balance(x.Today).Left == 0 }
func run(bin string, args ...string) (string, error) {
	ctx, c := context.WithTimeout(context.Background(), 4*time.Second)
	defer c()
	b, e := exec.CommandContext(ctx, bin, args...).Output()
	if e != nil {
		return "", fmt.Errorf("%s: %w", bin, e)
	}
	return string(b), nil
}
func rule(b string, a ...string) error {
	_, e := run(b, append([]string{"-w", "2", "-t", "mangle"}, a...)...)
	return e
}
func setup() error {
	for _, b := range tools {
		if rule(b, "-L", chain, "-n") != nil {
			if e := rule(b, "-N", chain); e != nil {
				return e
			}
		}
		for _, h := range [][]string{{"PREROUTING", "-i"}, {"POSTROUTING", "-o"}} {
			args := []string{h[0], h[1], "wwan+", "-j", chain}
			if rule(b, append([]string{"-C"}, args...)...) != nil {
				if e := rule(b, append([]string{"-I"}, args...)...); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
func sample() (raw [4]int64, block [2]bool, err error) {
	for i, b := range tools {
		data, e := run(b+"-save", "-c", "-t", "mangle")
		if e != nil {
			return raw, block, e
		}
		found := 0
		for _, l := range strings.Split(data, "\n") {
			if strings.Contains(l, "-A "+chain+" -j DROP") {
				block[i] = true
			}
			for j, h := range []string{"-A PREROUTING -i wwan+ -j ", "-A POSTROUTING -o wwan+ -j "} {
				if strings.HasSuffix(l, h+chain) {
					p := strings.SplitN(strings.SplitN(l, "]", 2)[0], ":", 2)
					if len(p) != 2 {
						return raw, block, fmt.Errorf("bad counters")
					}
					raw[2*i+j], e = strconv.ParseInt(p[1], 10, 64)
					if e != nil {
						return raw, block, e
					}
					found++
				}
			}
		}
		if found != 2 {
			return raw, block, fmt.Errorf("missing %s rules", b)
		}
	}
	return
}
func save() error {
	b, _ := json.Marshal(s)
	if e := os.WriteFile(file+".tmp", b, 0600); e != nil {
		return e
	}
	if e := os.Rename(file+".tmp", file); e != nil {
		return e
	}
	lastSave = time.Now()
	dirty = false
	return nil
}

var boot string

func tick(plan *Change) error {
	raw, blocks, e := sample()
	if e != nil {
		if e = setup(); e != nil {
			return e
		}
		raw, blocks, e = sample()
		if e != nil {
			return e
		}
	}
	prev := s
	prev.Packs = slices.Clone(s.Packs)
	s.Error = ""
	now := time.Now().In(zone)
	s.update(now, boot, raw)
	if plan != nil {
		if e := s.change(*plan, now); e != nil {
			return e
		}
	}
	want := s.over()
	if !reflect.DeepEqual(prev, s) {
		dirty = true
	}
	if want != s.Blocked || plan != nil || prev.Period != s.Period || dirty && time.Since(lastSave) > time.Minute {
		if e = save(); e != nil {
			if plan != nil {
				s = prev
			}
			return e
		}
	}
	for i, b := range tools {
		if blocks[i] != want {
			op := "-D"
			if want {
				op = "-A"
			}
			if e = rule(b, op, chain, "-j", "DROP"); e != nil {
				return e
			}
		}
	}
	if s.Blocked != want {
		s.Blocked = want
		return save()
	}
	return nil
}
func handle(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if r.Method == "POST" {
		var p Change
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&p) != nil || d.Decode(new(any)) != io.EOF {
			http.Error(w, "参数无效", 400)
			return
		}
		if e := tick(&p); e != nil {
			http.Error(w, e.Error(), 409)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		State
		Balance Balance
	}{s, s.balance(s.Today)})
}
func main() {
	id, e := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if e != nil {
		log.Fatal(e)
	}
	boot = strings.TrimSpace(string(id))
	data, e := os.ReadFile(file)
	if os.IsNotExist(e) {
		s.Day = 1
		s.Warn = 80
		s.Since = time.Now().In(zone).Format("2006-01-02 15:04")
	} else if e != nil || json.Unmarshal(data, &s) != nil || !s.Plan.valid() {
		log.Fatal("invalid state")
	}
	if e = setup(); e != nil {
		log.Fatal(e)
	}
	if e = tick(nil); e != nil {
		log.Fatal(e)
	}
	path := os.Getenv("FLOW_SOCKET")
	if path == "" {
		path = "/run/flow410/api.sock"
	}
	os.Remove(path)
	l, e := net.Listen("unix", path)
	if e != nil {
		log.Fatal(e)
	}
	if e = os.Chmod(path, 0660); e != nil {
		log.Fatal(e)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", handle)
	if os.Getenv("FLOW_SOCKET") == "" {
		go wifi.poll()
		mux.HandleFunc("/_410/radio", wifi.serve)
	}
	go func() { log.Fatal(http.Serve(l, mux)) }()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	for {
		select {
		case <-sig:
			mu.Lock()
			tick(nil)
			save()
			return
		case <-time.After(3 * time.Second):
			mu.Lock()
			if e := tick(nil); e != nil {
				s.Error = e.Error()
				log.Print(e)
			}
			mu.Unlock()
		}
	}
}
