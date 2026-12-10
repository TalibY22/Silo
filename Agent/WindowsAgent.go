// Windows EDR Agent for Silo
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/kardianos/service"
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
	gopsutilnet "github.com/shirou/gopsutil/net"
	"github.com/shirou/gopsutil/process"
)

var (
	ServerURL        = "http://localhost:8080"
	AgentID          = "1"
	AgentKey         = ""
	winLostMode      = false
	winScreenMu      sync.Mutex
	winScreenActive  bool
	winPtyMu         sync.Mutex
	winPtyCmd        *exec.Cmd
	winPtyStdin      io.WriteCloser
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

func collectWinTelemetry() map[string]interface{} {
	hostname, _ := os.Hostname()
	osVer := runtime.GOOS
	serial := ""
	if info, err := host.Info(); err == nil {
		osVer = fmt.Sprintf("%s %s", info.Platform, info.PlatformVersion)
		serial = info.HostID
	}
	var cpuP, memP, diskP float64
	var cpuModel string
	var totalRAM uint64
	if c, err := cpu.Percent(200*time.Millisecond, false); err == nil && len(c) > 0 {
		cpuP = c[0]
	}
	if infos, err := cpu.Info(); err == nil && len(infos) > 0 {
		cpuModel = infos[0].ModelName
	}
	if m, err := mem.VirtualMemory(); err == nil {
		memP = m.UsedPercent
		totalRAM = m.Total / (1024 * 1024)
	}
	if d, err := disk.Usage("C:"); err == nil {
		diskP = d.UsedPercent
	}
	fwEnabled := false
	if out, err := exec.Command("netsh", "advfirewall", "show", "allprofiles", "state").Output(); err == nil && strings.Contains(string(out), "ON") {
		fwEnabled = true
	}
	diskEnc := false
	if out, err := exec.Command("manage-bde", "-status", "C:").Output(); err == nil && strings.Contains(string(out), "Protection On") {
		diskEnc = true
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
	return map[string]interface{}{
		"agent_id":         AgentID,
		"hostname":         hostname,
		"os_version":       osVer,
		"architecture":     runtime.GOARCH,
		"ip_address":       ipAddr,
		"mac_address":      macAddr,
		"cpu_usage":        cpuP,
		"mem_usage":        memP,
		"disk_usage":       diskP,
		"cpu_model":        cpuModel,
		"total_ram_mb":     totalRAM,
		"serial_number":    serial,
		"battery_pct":      -1,
		"firewall_enabled": fwEnabled,
		"disk_encrypted":   diskEnc,
		"lost_mode":        winLostMode,
	}
}

func monitorWinHealth() {
	sendHB := func() {
		postWithKey(ServerURL+"/health?agent_id="+AgentID, collectWinTelemetry())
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

	if c.Command == "browse" || strings.HasPrefix(c.Command, "browse ") {
		dirPath := `C:\`
		if strings.HasPrefix(c.Command, "browse ") {
			arg := strings.TrimSpace(strings.TrimPrefix(c.Command, "browse "))
			if arg != "" && arg != "/" {
				dirPath = arg
			}
		}
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: fmt.Sprintf(`{"error": %q}`, err.Error()), Status: "completed"})
			return
		}
		type fileEntry struct {
			Name  string `json:"name"`
			Path  string `json:"path"`
			Size  int64  `json:"size"`
			IsDir bool   `json:"is_dir"`
			Mode  string `json:"mode"`
		}
		var items []fileEntry
		for _, e := range entries {
			info, _ := e.Info()
			var sz int64
			var mode string
			if info != nil {
				sz = info.Size()
				mode = info.Mode().String()
			}
			items = append(items, fileEntry{
				Name: e.Name(), Path: filepath.Join(dirPath, e.Name()),
				Size: sz, IsDir: e.IsDir(), Mode: mode,
			})
		}
		b, _ := json.Marshal(map[string]interface{}{"dir": dirPath, "entries": items})
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: string(b), Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "download ") {
		filePath := strings.TrimSpace(strings.TrimPrefix(c.Command, "download "))
		msg := uploadWinFile(filePath)
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "sockets" || c.Command == "netstat" {
		conns, err := gopsutilnet.Connections("inet")
		outStr := "[]"
		if err == nil {
			if b, err := json.Marshal(conns); err == nil {
				outStr = string(b)
			}
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: outStr, Status: "completed"})
		return
	}

	if c.Command == "screenshot" || c.Command == "snap" {
		msg := takeWinScreenshot()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "fetch ") {
		parts := strings.Fields(strings.TrimPrefix(c.Command, "fetch "))
		if len(parts) < 1 {
			postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Usage: fetch <url> [dest_path]", Status: "completed"})
			return
		}
		dest := filepath.Join(os.TempDir(), filepath.Base(parts[0]))
		if len(parts) >= 2 {
			dest = parts[1]
		}
		msg := fetchWinFile(parts[0], dest)
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "isolate ") {
		filePath := strings.TrimSpace(strings.TrimPrefix(c.Command, "isolate "))
		sha := hashFile(filePath)
		qPath := filePath + ".isolated"
		msg := ""
		if err := os.Rename(filePath, qPath); err != nil {
			msg = fmt.Sprintf("Failed to isolate %s: %v", filePath, err)
		} else {
			exec.Command("attrib", "+h", "+s", qPath).Run()
			postWithKey(ServerURL+"/quarantine", map[string]string{
				"agent_id":        AgentID,
				"original_path":   filePath,
				"quarantine_path": qPath,
				"sha256":          sha,
				"original_mode":   "0644",
				"status":          "quarantined",
			})
			msg = fmt.Sprintf("Isolated %s to %s (SHA256: %s)", filePath, qPath, sha)
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "restore ") {
		parts := strings.Fields(strings.TrimPrefix(c.Command, "restore "))
		if len(parts) < 2 {
			return
		}
		exec.Command("attrib", "-h", "-s", parts[0]).Run()
		msg := fmt.Sprintf("Restored %s", parts[1])
		if err := os.Rename(parts[0], parts[1]); err != nil {
			msg = fmt.Sprintf("Failed to restore: %v", err)
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "isolate-host" {
		msg := isolateWinHost()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "unisolate-host" {
		exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name=SiloIsolateOut").Run()
		exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name=SiloIsolateIn").Run()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Windows host isolation lifted", Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "block-ip ") {
		ip := strings.TrimSpace(strings.TrimPrefix(c.Command, "block-ip "))
		exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=SiloBlock_"+ip, "dir=in", "action=block", "remoteip="+ip).Run()
		exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=SiloBlockOut_"+ip, "dir=out", "action=block", "remoteip="+ip).Run()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Blocked IP " + ip, Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "unblock-ip ") {
		ip := strings.TrimSpace(strings.TrimPrefix(c.Command, "unblock-ip "))
		exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name=SiloBlock_"+ip).Run()
		exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name=SiloBlockOut_"+ip).Run()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Unblocked IP " + ip, Status: "completed"})
		return
	}

	if c.Command == "reboot" {
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Rebooting Windows endpoint in 5s...", Status: "completed"})
		exec.Command("shutdown", "/r", "/t", "5").Run()
		return
	}

	if c.Command == "shutdown" {
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Shutting down Windows endpoint in 5s...", Status: "completed"})
		exec.Command("shutdown", "/s", "/t", "5").Run()
		return
	}

	if c.Command == "lock-screen" {
		exec.Command("rundll32.exe", "user32.dll,LockWorkStation").Run()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Workstation locked", Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "notify ") {
		msgText := strings.TrimSpace(strings.TrimPrefix(c.Command, "notify "))
		exec.Command("msg", "*", msgText).Run()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Notification sent", Status: "completed"})
		return
	}

	if c.Command == "services" {
		ps := `Get-Service | Select-Object @{N='name';E={$_.Name}},@{N='status';E={$_.Status.ToString()}},@{N='description';E={$_.DisplayName}} | ConvertTo-Json -Compress`
		out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).Output()
		res := "[]"
		if err == nil && len(out) > 0 {
			res = strings.TrimSpace(string(out))
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: res, Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "service-start ") || strings.HasPrefix(c.Command, "service-stop ") || strings.HasPrefix(c.Command, "service-restart ") {
		parts := strings.Fields(c.Command)
		if len(parts) < 2 {
			return
		}
		action := strings.TrimPrefix(parts[0], "service-")
		svcName := parts[1]
		var psCmd string
		switch action {
		case "start":
			psCmd = fmt.Sprintf("Start-Service -Name '%s'", svcName)
		case "stop":
			psCmd = fmt.Sprintf("Stop-Service -Name '%s' -Force", svcName)
		case "restart":
			psCmd = fmt.Sprintf("Restart-Service -Name '%s' -Force", svcName)
		}
		out, err := exec.Command("powershell", "-NoProfile", "-Command", psCmd).CombinedOutput()
		msg := fmt.Sprintf("Service %s %s ok", svcName, action)
		if err != nil {
			msg = fmt.Sprintf("Service %s %s failed: %v %s", svcName, action, err, string(out))
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "software-inventory" {
		ps := `Get-ItemProperty HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*,HKLM:\Software\Wow6432Node\Microsoft\Windows\CurrentVersion\Uninstall\* -ErrorAction SilentlyContinue | Where-Object { $_.DisplayName } | Select-Object @{N='name';E={$_.DisplayName}},@{N='version';E={$_.DisplayVersion}} | ConvertTo-Json -Compress`
		out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).Output()
		res := "[]"
		if err == nil && len(out) > 0 {
			res = strings.TrimSpace(string(out))
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: res, Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "install-pkg ") {
		pkg := strings.TrimSpace(strings.TrimPrefix(c.Command, "install-pkg "))
		out, err := exec.Command("winget", "install", "--id", pkg, "--silent", "--accept-package-agreements", "--accept-source-agreements").CombinedOutput()
		msg := fmt.Sprintf("Installed %s:\n%s", pkg, string(out))
		if err != nil {
			msg = fmt.Sprintf("Install failed: %v\n%s", err, string(out))
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "update-system" {
		out, err := exec.Command("winget", "upgrade", "--all", "--silent", "--accept-package-agreements", "--accept-source-agreements").CombinedOutput()
		msg := "Windows packages upgraded:\n" + string(out)
		if err != nil {
			msg = fmt.Sprintf("Upgrade failed: %v\n%s", err, string(out))
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "update-agent" {
		dlURL := fmt.Sprintf("%s/agents/%s/download?rebuild=1", ServerURL, AgentID)
		newExe := filepath.Join(os.TempDir(), "silo-agent-new.exe")
		msg := fetchWinFile(dlURL, newExe)
		if exePath, err := os.Executable(); err == nil {
			bat := fmt.Sprintf("@echo off\r\ntimeout /t 2 >nul\r\nnet stop SiloEDR >nul 2>&1\r\nmove /Y \"%s\" \"%s\"\r\nnet start SiloEDR >nul 2>&1\r\ndel \"%%~f0\"\r\n", newExe, exePath)
			batPath := filepath.Join(os.TempDir(), "silo-update.bat")
			_ = os.WriteFile(batPath, []byte(bat), 0644)
			_ = exec.Command("cmd", "/C", "start", "/B", batPath).Start()
			msg = "Windows agent self-update scheduled and restarting service..."
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "lost-mode-on" {
		winLostMode = true
		exec.Command("rundll32.exe", "user32.dll,LockWorkStation").Run()
		_ = takeWinScreenshot()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Lost Mode ENABLED: workstation locked & screenshot captured", Status: "completed"})
		return
	}

	if c.Command == "lost-mode-off" {
		winLostMode = false
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Lost Mode DISABLED", Status: "completed"})
		return
	}

	if c.Command == "remote-wipe CONFIRM" {
		home, _ := os.UserHomeDir()
		wiped := []string{}
		for _, sub := range []string{"Documents", "Downloads"} {
			t := filepath.Join(home, sub)
			if err := os.RemoveAll(t); err == nil {
				wiped = append(wiped, t)
			}
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Remote wipe executed on: " + strings.Join(wiped, ", "), Status: "completed"})
		return
	}

	if c.Command == "users" {
		ps := `Get-LocalUser | Select-Object @{N='username';E={$_.Name}},@{N='uid';E={$_.SID.Value}},@{N='is_admin';E={$_.Enabled}} | ConvertTo-Json -Compress`
		out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).Output()
		res := "[]"
		if err == nil && len(out) > 0 {
			res = strings.TrimSpace(string(out))
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: res, Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "disable-user ") {
		usr := strings.TrimSpace(strings.TrimPrefix(c.Command, "disable-user "))
		out, err := exec.Command("powershell", "-NoProfile", "-Command", fmt.Sprintf("Disable-LocalUser -Name '%s'", usr)).CombinedOutput()
		msg := "Disabled local user: " + usr
		if err != nil {
			msg = fmt.Sprintf("Failed: %v %s", err, string(out))
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
		return
	}

	if c.Command == "check-compliance" {
		payload := collectWinTelemetry()
		postWithKey(ServerURL+"/health?agent_id="+AgentID, payload)
		b, _ := json.Marshal(payload)
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: string(b), Status: "completed"})
		return
	}

	if c.Command == "scan-lan" {
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: scanWinLANJSON(), Status: "completed"})
		return
	}

	if c.Command == "scan" || strings.HasPrefix(c.Command, "scan ") {
		dir := `C:\Users`
		if strings.HasPrefix(c.Command, "scan ") {
			d := strings.TrimSpace(strings.TrimPrefix(c.Command, "scan "))
			if d != "" {
				dir = d
			}
		}
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: scanWinMalware(dir), Status: "completed"})
		return
	}

	if c.Command == "screen-stream-start" {
		go startWinScreenStream()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Live screen stream started (60s)", Status: "completed"})
		return
	}

	if c.Command == "screen-stream-stop" {
		winScreenMu.Lock()
		winScreenActive = false
		winScreenMu.Unlock()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Live screen stream stopped", Status: "completed"})
		return
	}

	if c.Command == "pty-start" {
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: startWinShell(), Status: "completed"})
		return
	}

	if strings.HasPrefix(c.Command, "pty-input ") {
		b64 := strings.TrimPrefix(c.Command, "pty-input ")
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			raw = []byte(b64 + "\r\n")
		}
		winPtyMu.Lock()
		if winPtyStdin != nil {
			_, _ = winPtyStdin.Write(raw)
		}
		winPtyMu.Unlock()
		return
	}

	if c.Command == "pty-stop" {
		stopWinShell()
		postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: "Interactive shell closed", Status: "completed"})
		return
	}

	out, err := exec.Command("cmd", "/C", c.Command).CombinedOutput()
	msg := string(out)
	if err != nil {
		msg = fmt.Sprintf("Error: %v\n%s", err, msg)
	}
	postWithKey(ServerURL+"/output", WinOutput{AgentID: AgentID, Given_command: c.Command, Output: msg, Status: "completed"})
}

func uploadWinFile(filePath string) string {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Sprintf("Failed to open %s: %v", filePath, err)
	}
	defer f.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("agent_id", AgentID)
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return fmt.Sprintf("Failed to create form file: %v", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return fmt.Sprintf("Failed to copy file: %v", err)
	}
	writer.Close()

	req, err := http.NewRequest(http.MethodPost, ServerURL+"/upload", body)
	if err != nil {
		return fmt.Sprintf("Failed to build request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if AgentKey != "" {
		req.Header.Set("X-Agent-Key", AgentKey)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return fmt.Sprintf("Upload failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("Server returned %s", resp.Status)
	}
	return fmt.Sprintf("Extracted %s successfully", filePath)
}

func fetchWinFile(fileURL, destPath string) string {
	resp, err := http.Get(fileURL)
	if err != nil {
		return fmt.Sprintf("Failed to download: %v", err)
	}
	defer resp.Body.Close()
	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Sprintf("Failed to create %s: %v", destPath, err)
	}
	defer out.Close()
	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Sprintf("Failed to write: %v", err)
	}
	return fmt.Sprintf("Deployed %s to %s", fileURL, destPath)
}

func takeWinScreenshot() string {
	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("win-screen-%d.png", time.Now().Unix()))
	ps := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms,System.Drawing; $b = [System.Windows.Forms.SystemInformation]::VirtualScreen; $bmp = New-Object System.Drawing.Bitmap $b.Width,$b.Height; $g = [System.Drawing.Graphics]::FromImage($bmp); $g.CopyFromScreen($b.Left,$b.Top,0,0,$bmp.Size); $bmp.Save('%s',[System.Drawing.Imaging.ImageFormat]::Png); $g.Dispose(); $bmp.Dispose()`, tmp)
	if out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).CombinedOutput(); err != nil {
		return fmt.Sprintf("Screenshot failed: %v %s", err, string(out))
	}
	defer os.Remove(tmp)
	return uploadWinFile(tmp)
}

func isolateWinHost() string {
	u, err := url.Parse(ServerURL)
	if err != nil {
		return "Invalid ServerURL"
	}
	c2Host := u.Hostname()
	if ips, err := net.LookupIP(c2Host); err == nil && len(ips) > 0 {
		c2Host = ips[0].String()
	}
	exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=SiloIsolateOut", "dir=out", "action=block", "remoteip=any").Run()
	exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=SiloIsolateIn", "dir=in", "action=block", "remoteip=any").Run()
	exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=SiloIsolateOutAllow", "dir=out", "action=allow", "remoteip="+c2Host).Run()
	exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=SiloIsolateInAllow", "dir=in", "action=allow", "remoteip="+c2Host).Run()
	return fmt.Sprintf("Windows host isolated via Windows Firewall (only C2 %s allowed)", c2Host)
}

func scanWinLANJSON() string {
	type lanDevice struct {
		IP        string `json:"ip"`
		MAC       string `json:"mac"`
		OpenPorts []int  `json:"open_ports"`
	}
	var devices []lanDevice
	seen := map[string]bool{}
	if out, err := exec.Command("arp", "-a").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && strings.Count(fields[0], ".") == 3 && strings.Contains(fields[1], "-") && !seen[fields[0]] {
				seen[fields[0]] = true
				mac := strings.ReplaceAll(fields[1], "-", ":")
				var ports []int
				for _, p := range []int{22, 80, 443, 445, 3389, 8080} {
					if c, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", fields[0], p), 200*time.Millisecond); err == nil {
						ports = append(ports, p)
						c.Close()
					}
				}
				devices = append(devices, lanDevice{IP: fields[0], MAC: mac, OpenPorts: ports})
			}
		}
	}
	b, _ := json.Marshal(devices)
	return string(b)
}

func scanWinMalware(dir string) string {
	blocked := map[string]string{}
	if resp, err := (&http.Client{Timeout: 5 * time.Second}).Get(ServerURL + "/malware-hashes"); err == nil {
		var res struct {
			Data []struct {
				SHA256 string `json:"sha256"`
				Name   string `json:"name"`
			} `json:"data"`
		}
		if json.NewDecoder(resp.Body).Decode(&res) == nil {
			for _, h := range res.Data {
				blocked[strings.ToLower(h.SHA256)] = h.Name
			}
		}
		resp.Body.Close()
	}
	var scanned int
	var quarantined []string
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || info.Size() > 25*1024*1024 {
			return nil
		}
		scanned++
		sha := strings.ToLower(hashFile(p))
		if name, hit := blocked[sha]; hit {
			qPath := p + ".isolated"
			if os.Rename(p, qPath) == nil {
				exec.Command("attrib", "+h", "+s", qPath).Run()
				quarantined = append(quarantined, fmt.Sprintf("%s (%s)", p, name))
			}
		}
		return nil
	})
	return fmt.Sprintf("Scanned %d files in %s. Quarantined %d matches: %v", scanned, dir, len(quarantined), quarantined)
}

func startWinScreenStream() {
	winScreenMu.Lock()
	if winScreenActive {
		winScreenMu.Unlock()
		return
	}
	winScreenActive = true
	winScreenMu.Unlock()

	sentAny := false
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		winScreenMu.Lock()
		active := winScreenActive
		winScreenMu.Unlock()
		if !active {
			return
		}
		tmp := filepath.Join(os.TempDir(), fmt.Sprintf("win-stream-%d.png", time.Now().UnixNano()))
		ps := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms,System.Drawing; $b = [System.Windows.Forms.SystemInformation]::VirtualScreen; $bmp = New-Object System.Drawing.Bitmap $b.Width,$b.Height; $g = [System.Drawing.Graphics]::FromImage($bmp); $g.CopyFromScreen($b.Left,$b.Top,0,0,$bmp.Size); $bmp.Save('%s',[System.Drawing.Imaging.ImageFormat]::Png); $g.Dispose(); $bmp.Dispose()`, tmp)
		out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).CombinedOutput()
		if err != nil {
			if !sentAny {
				postWithKey(ServerURL+"/output", WinOutput{
					AgentID:       AgentID,
					Given_command: "screen-stream-start",
					Output:        fmt.Sprintf("Screen capture failed (note: Windows Service Session 0 blocks desktop capture; run agent with -mode normal in user session): %v %s", err, string(out)),
					Status:        "completed",
				})
				break
			}
		} else {
			if b, err := os.ReadFile(tmp); err == nil {
				postWithKey(fmt.Sprintf("%s/agents/%s/screen-frame", ServerURL, AgentID), map[string]string{
					"image": base64.StdEncoding.EncodeToString(b),
				})
				sentAny = true
			}
			_ = os.Remove(tmp)
		}
		time.Sleep(800 * time.Millisecond)
	}
	winScreenMu.Lock()
	winScreenActive = false
	winScreenMu.Unlock()
}

func stopWinShell() {
	winPtyMu.Lock()
	defer winPtyMu.Unlock()
	if winPtyStdin != nil {
		_ = winPtyStdin.Close()
		winPtyStdin = nil
	}
	if winPtyCmd != nil && winPtyCmd.Process != nil {
		_ = winPtyCmd.Process.Kill()
		winPtyCmd = nil
	}
}

func startWinShell() string {
	stopWinShell()
	winPtyMu.Lock()
	defer winPtyMu.Unlock()
	cmd := exec.Command("cmd.exe")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err.Error()
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err.Error()
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err.Error()
	}
	winPtyCmd = cmd
	winPtyStdin = stdin
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				postWithKey(fmt.Sprintf("%s/agents/%s/pty-output", ServerURL, AgentID), map[string]string{
					"output": string(buf[:n]),
				})
			}
			if err != nil {
				break
			}
		}
		stopWinShell()
	}()
	return "Interactive Windows shell started"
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
