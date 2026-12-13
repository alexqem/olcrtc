// ai-generated: myteam spike repro - WS observation loop (ping/pong, frame log, actions).
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type wsOpts struct {
	name       string
	observe    time.Duration
	action     string // hangup | abrupt | close
	framesFile string
	rawURL     string // prebuilt WS URL (dial subcommand); skips wsURL()
	extraQuery string // appended to the endpoint query (dial probes)
}

type frameRow struct {
	T    string `json:"t"`
	Dir  string `json:"dir"`
	Text string `json:"text"`
}

type frameSink struct {
	f *os.File
}

func newFrameSink(path string) *frameSink {
	s := &frameSink{}
	if path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			s.f = f
		}
	}
	return s
}

func (s *frameSink) log(dir, text string) {
	if s.f != nil {
		b, _ := json.Marshal(frameRow{T: time.Now().UTC().Format(time.RFC3339Nano), Dir: dir, Text: text})
		s.f.Write(append(b, '\n'))
	}
	preview := text
	if len(preview) > 300 {
		preview = preview[:300] + "..."
	}
	fmt.Printf("[ws %s] %s\n", dir, preview)
}

func (s *frameSink) close() {
	if s.f != nil {
		s.f.Close()
	}
}

// observeWS connects, answers server pings, logs frames, then acts per opts.action.
func observeWS(endpoint string, o wsOpts) error {
	dialer := websocket.Dialer{HandshakeTimeout: 15 * time.Second}
	url := endpoint
	if o.rawURL != "" {
		url = o.rawURL
	} else {
		url = wsURL(endpoint)
	}
	if o.extraQuery != "" {
		sep := "?"
		if strings.Contains(url, "?") {
			sep = "&"
		}
		url = url + sep + o.extraQuery
	}
	conn, resp, err := dialer.Dial(url, nil)
	if err != nil {
		if resp != nil {
			return fmt.Errorf("ws dial: %w (http %d)", err, resp.StatusCode)
		}
		return fmt.Errorf("ws dial: %w", err)
	}
	defer conn.Close()
	sink := newFrameSink(o.framesFile)
	defer sink.close()

	sink.log("in", "<connected>")
	deadline := time.Now().Add(o.observe)
	var seq int64

	for time.Now().Before(deadline) {
		_ = conn.SetReadDeadline(deadline)
		mt, data, rerr := conn.ReadMessage()
		if rerr != nil {
			var closeErr *websocket.CloseError
			if errors.As(rerr, &closeErr) {
				sink.log("err", fmt.Sprintf("close frame code=%d text=%q", closeErr.Code, closeErr.Text))
				break
			}
			sink.log("err", fmt.Sprintf("read error: %v (%T)", rerr, rerr))
			break
		}
		if mt != websocket.TextMessage {
			continue
		}
		text := string(data)
		sink.log("in", text)
		if text == "ping" {
			sink.log("out", "pong")
			_ = conn.WriteMessage(websocket.TextMessage, []byte("pong"))
			continue
		}
		if strings.HasPrefix(text, "{") {
			summarizeFrame(text)
		}
	}

	switch o.action {
	case "hangup":
		seq++
		msg := fmt.Sprintf(`{"command":"hangup","sequence":%d,"reason":"HUNGUP"}`, seq)
		sink.log("out", msg)
		_ = conn.WriteMessage(websocket.TextMessage, []byte(msg))
		time.Sleep(2 * time.Second)
	case "abrupt":
		sink.log("out", "<abrupt process exit, no close frame>")
		os.Exit(1)
	}
	_ = conn.WriteControl(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"), time.Now().Add(time.Second))
	return nil
}

func isTimeout(err error) bool {
	s := err.Error()
	return strings.Contains(s, "timeout") || strings.Contains(s, "use of closed")
}

// summarizeFrame prints a compact view of JSON signaling frames.
func summarizeFrame(text string) {
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		return
	}
	kind := "?"
	if t, ok := m["type"].(string); ok {
		kind = "type=" + t
	} else if c, ok := m["command"].(string); ok {
		kind = "cmd=" + c
	} else if r, ok := m["response"].(string); ok {
		kind = "resp=" + r
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	fmt.Printf("[frame] %s keys=%v\n", kind, keys)
}