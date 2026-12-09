// Windows EDR Agent for Silo
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/kardianos/service"
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
	"github.com/shirou/gopsutil/process"
)

var (
	ServerURL = "http://localhost:8080"
	AgentID   = "1"
	AgentKey  = ""
)

type WinLog struct {
	AgentID        string      `json:"agent_id"`
	Timestamp      string      `json:"timestamp"`
	Event          string      `json:"event"`
	Details        string      `json:"details"`
	Severity       string      `json:"severity"`
	AdditionalData interface{} `json:"additional_data,omitempty"`
}

type WinCommand struct {
	ID        uint   `json:"id"`
	Command   string `json:"command"`
	Arguments string `json:"arguments"`
}

type WinCommandResp struct {
	Data []WinCommand `json:"data"`
}

type WinOutput struct {
	AgentID       string `json:"agent_id"`
	Given_command string `json:"given_command"`
	Output        string `json:"output"`
	Status        string `json:"status"`
}

type WinProgram struct {
	exit chan struct{}
}

func (p *WinProgram) Start(s service.Service) error {
	p.exit = make(chan struct{})
	go p.run()
	return nil
}

func (p *WinProgram) Stop(s service.Service) error {
	close(p.exit)
	return nil
}

func (p *WinProgram) run() {
	if home, err := os.UserHomeDir(); err == nil {
		for _, dir := range []string{filepath.Join(home, "Downloads"), filepath.Join(home, "Desktop")} {
			if _, err := os.Stat(dir); err == nil {
				go watchWinFiles(dir)
			}
		}
	}
	go monitorWinProcesses()
	go monitorWinHealth()
	go subscribeWinCommands(p.exit)
	go pollWinCommands(p.exit)
	<-p.exit
}

func postWithKey(url string, payload interface{}) {
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(b))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if AgentKey != "" {
		req.Header.Set("X-Agent-Key", AgentKey)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	if resp, err := client.Do(req); err == nil {
		resp.Body.Close()
	}
}

func hashFile(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func watchWinFiles(path string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	defer watcher.Close()
	_ = filepath.Walk(path, func(sub string, info os.FileInfo, err error) error {
		if err == nil && info.IsDir() {
			return watcher.Add(sub)
		}
		return nil
	})

	last := make(map[string]time.Time)
	for {
		select {
		case ev := <-watcher.Events:
			if ev.Op&(fsnotify.Create|fsnotify.Write) != 0 {
				if t, ok := last[ev.Name]; ok && time.Since(t) < time.Second {
					continue
				}
				last[ev.Name] = time.Now()
				ext := strings.ToLower(filepath.Ext(ev.Name))
				sev := "low"
				if ext == ".exe" || ext == ".ps1" || ext == ".bat" || ext == ".dll" {
					sev = "high"
				}
				postWithKey(ServerURL+"/logs", WinLog{
					AgentID:   AgentID,
					Timestamp: time.Now().Format(time.RFC3339),
					Event:     "file_event",
					Details:   fmt.Sprintf("File event: %s on %s", ev.Op, ev.Name),
					Severity:  sev,
					AdditionalData: map[string]string{
						"path":   ev.Name,
						"sha256": hashFile(ev.Name),
					},
				})
			}
		case <-watcher.Errors:
		}
	}
}

func monitorWinProcesses() {
	seen := make(map[int32]int64)
	if procs, err := process.Processes(); err == nil {
		for _, p := range procs {
			if ct, err := p.CreateTime(); err == nil {
				seen[p.Pid] = ct
			}
		}
	}
	for {
		time.Sleep(3 * time.Second)
		procs, err := process.Processes()
		if err != nil {
			continue
		}
		for _, p := range procs {
			ct, err := p.CreateTime()
			if err != nil {
				continue
			}
			if prev, ok := seen[p.Pid]; ok && prev == ct {
				continue
			}
			seen[p.Pid] = ct
			name, _ := p.Name()
			cmd, _ := p.Cmdline()
			usr, _ := p.Username()
			sev := "low"
			lowCmd := strings.ToLower(cmd)
			if strings.Contains(lowCmd, "-enc") || strings.Contains(lowCmd, "bypass") || strings.Contains(lowCmd, "downloadstring") {
				sev = "high"
			}
			postWithKey(ServerURL+"/logs", WinLog{
				AgentID:   AgentID,
				Timestamp: time.Now().Format(time.RFC3339),
				Event:     "process_created",
				Details:   fmt.Sprintf("New process: %s (PID: %d, User: %s) %s", name, p.Pid, usr, cmd),
				Severity:  sev,
			})
		}
	}
}

func monitorWinHealth() {
	sendHB := func() {
		hostname, _ := os.Hostname()
		osVer := runtime.GOOS
		if info, err := host.Info(); err == nil {
			osVer = fmt.Sprintf("%s %s", info.Platform, info.PlatformVersion)
		}
		var cpuP, memP, diskP float64
		if c, err := cpu.Percent(200*time.Millisecond, false); err == nil && len(c) > 0 {
			cpuP = c[0]
		}
		if m, err := mem.VirtualMemory(); err == nil {
			memP = m.UsedPercent
		}
		if d, err := disk.Usage("C:"); err == nil {
			diskP = d.UsedPercent
		}
		ipAddr, macAddr := "", ""
		if ifaces, err := net.Interfaces(); err == nil {
			for _, iface := range ifaces {
				if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
					continue
				}
				if addrs, err := iface.Addrs(); err == nil {
					for _, a := range addrs {
						if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
							ipAddr = ipnet.IP.String()
							macAddr = iface.HardwareAddr.String()
							break
						}
					}
				}
				if ipAddr != "" {
					break
				}
			}
		}
		postWithKey(ServerURL+"/health?agent_id="+AgentID, map[string]interface{}{
			"agent_id":     AgentID,
			"hostname":     hostname,
			"os_version":   osVer,
			"architecture": runtime.GOARCH,
			"ip_address":   ipAddr,
			"mac_address":  macAddr,
			"cpu_usage":    cpuP,
			"mem_usage":    memP,
			"disk_usage":   diskP,
		})
	}
	sendHB()
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for range t.C {
		sendHB()
	}
}

func subscribeWinCommands(exit chan struct{}) {
	for {
		select {
		case <-exit:
			return
		default:
		}
		req, err := http.NewRequest(http.MethodGet, ServerURL+"/events/commands?agent_id="+AgentID, nil)
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		if AgentKey != "" {
			req.Header.Set("X-Agent-Key", AgentKey)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		scanner := bufio.NewScanner(resp.Body)
		var ev string
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "event:") {
				ev = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			} else if strings.HasPrefix(line, "data:") && ev == "command" {
				var c WinCommand
				if json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data:"))), &c) == nil && c.Command != "" {
					go execWinCommand(c)
				}
				ev = ""
			}
		}
		resp.Body.Close()
		time.Sleep(3 * time.Second)
	}
}

func pollWinCommands(exit chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			req, err := http.NewRequest(http.MethodGet, ServerURL+"/command?agent_id="+AgentID, nil)
			if err != nil {
				continue
			}
			if AgentKey != "" {
				req.Header.Set("X-Agent-Key", AgentKey)
			}
			resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
			if err != nil {
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			var r WinCommandResp
			if json.Unmarshal(body, &r) == nil {
				for _, c := range r.Data {
					if c.Command != "" {
						execWinCommand(c)
					}
				}
			}
		case <-exit:
			return
		}
	}
}

func execWinCommand(c WinCommand) {
	if c.Command == "ps" || c.Command == "processes" {
		type pInfo struct {
			PID     int32   `json:"pid"`
			PPID    int32   `json:"ppid"`
			Name    string  `json:"name"`
			User    string  `json:"user"`
			CPU     float64 `json:"cpu"`
			Mem     float32 `json:"mem"`
			Cmdline string  `json:"cmdline"`
		}
		var list []pInfo
		if procs, err := process.Processes(); err == nil {
			for _, p := range procs {
				n, _ := p.Name()
				pp, _ := p.Ppid()
				u, _ := p.Username()
				cp, _ := p.CPUPercent()
				mp, _ := p.MemoryPercent()
				cl, _ := p.Cmdline()
				list = append(list, pInfo{PID: p.Pid, PPID: pp, Name: n, User: u, CPU: cp, Mem: mp, Cmdline: cl})
			}
		}
		b, _ := json.Marshal(list)
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: string(b), Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "kill ") {
		pid := strings.TrimSpace(strings.TrimPrefix(c.Command, "kill "))
		out, err := exec.Command("taskkill", "/F", "/PID", pid).CombinedOutput()
		msg := string(out)
		if err != nil {
			msg = fmt.Sprintf("Error: %v %s", err, msg)
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	out, err := exec.Command("cmd", "/C", c.Command).CombinedOutput()
	msg := string(out)
	if err != nil {
		msg = fmt.Sprintf("Error: %v\n%s", err, msg)
	}
	postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
}

func main() {
	api := flag.String("api", ServerURL, "API URL")
	mode := flag.String("mode", "service", "service or normal")
	flag.Parse()
	ServerURL = *api

	prg := &WinProgram{}
	s, err := service.New(prg, &service.Config{
		Name:        "Silo",
		DisplayName: "Silo EDR Agent",
		Description: "Silo Endpoint Detection and Response Agent",
	})
	if err != nil {
		return
	}
	if *mode == "normal" {
		prg.run()
		return
	}
	_ = s.Run()
}
