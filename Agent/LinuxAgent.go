// Complete EDR (Endpoint Detection and Response) Agent
// Requires admin/root privileges to run
// Monitors files, processes, network, registry, PowerShell, and DNS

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
	"io/ioutil"
	"log"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/kardianos/service"
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
	gopsutilnet "github.com/shirou/gopsutil/net"
	"github.com/shirou/gopsutil/process"
)

// Log represen
type Log struct {
	AgentID        string      `json:"agent_id"`
	Timestamp      string      `json:"timestamp"`
	Event          string      `json:"event"`
	Details        string      `json:"details"`
	Severity       string      `json:"severity"`
	AdditionalData interface{} `json:"additional_data,omitempty"`
}

type Output struct {
	AgentID       string `json:"agent_id"`
	Given_command string `json:"given_command"`
	Output        string `json:"output"`
	Status        string `json:"status"`
}


type NetworkConnection struct {
	SourceIP    string `json:"source_ip"`
	DestIP      string `json:"dest_ip"`
	SourcePort  int    `json:"source_port"`
	DestPort    int    `json:"dest_port"`
	Protocol    string `json:"protocol"`
	ProcessID   int32  `json:"process_id"`
	ProcessName string `json:"process_name"`
}

// DNSQuery represents a DNS query
type DNSQuery struct {
	Domain      string    `json:"domain"`
	QueryType   string    `json:"query_type"`
	Timestamp   time.Time `json:"timestamp"`
	ProcessID   int32     `json:"process_id"`
	ProcessName string    `json:"process_name"`
}

// PowerShellCommand represents a PowerShell command execution


// SuspiciousProcess represents a potentially malicious process
type SuspiciousProcess struct {
	PID         int32    `json:"pid"`
	Name        string   `json:"name"`
	CommandLine string   `json:"command_line"`
	Parent      int32    `json:"parent_pid"`
	Children    []int32  `json:"child_pids"`
	Connections []string `json:"network_connections"`
}

// Terminal COmmands
type TerminalActivity struct {
	Command     string
	Args        []string
	ProcessID   int
	User        string
	Timestamp   time.Time
	IsSudo      bool
	RealCommand string
	RealUser    string // Original user when using sudo
}

type Command struct {
	ID        uint   `json:"id"`
	Command   string `json:"command"`
	Arguments string `json:"arguments"`
}

type Response struct {
	Data []Command `json:"data"`
}

// Program represents the service
type Program struct {
	exit chan struct{}
}

const (
	min        = 20 * time.Second
)

var (
	ServerURL      = "http://localhost:8080"
	AgentID        = "5"
	AgentKey       = ""
	isHostIsolated = false
	isLostMode     = false
	backendURL     string
	OutputURL      string
	uploadURL      string
	commandURL     string
	quarantineURL  string
	eventsCmdURL   string
)
type eventCache struct {
	lastEvents map[string]time.Time
}

// Caching to prevent dupplicate logsv
func newEventCache() *eventCache {
	return &eventCache{
		lastEvents: make(map[string]time.Time),
	}
}

func (c *eventCache) shouldLog(eventKey string) bool {
	lastTime, exists := c.lastEvents[eventKey]
	now := time.Now()

	if !exists || now.Sub(lastTime) > min {
		c.lastEvents[eventKey] = now
		return true
	}
	return false
}

var (
	suspiciousProcessNames = []string{
		"mimikatz", "psexec", "powersploit",
		"bloodhound", "cobalt", "metasploit",
	}

	suspiciousCommandPatterns = []string{
		"-enc", "base64", "bypass", "hidden",
		"downloadstring", "invoke-expression",
		"iex", "webclient", "bitstransfer",
	}
)

// Add a global variable to track the current working directory
var currentWorkingDir string

// Initialize the current working directory at startup
func init() {
	var err error
	currentWorkingDir, err = os.Getwd()
	if err != nil {
		log.Printf("Failed to get current directory: %v", err)
		currentWorkingDir = "/"
	}
}

// Service interface implementation
func (p *Program) Start(s service.Service) error {
	p.exit = make(chan struct{})
	go p.run()
	return nil
}

func (p *Program) Stop(s service.Service) error {
	close(p.exit)
	return nil
}

// PROGRAM ENTRY POINT
func (p *Program) run() {
	agentID := generateAgentID()

	// Start all monitoring functions
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		if runtime.GOOS == "linux" {
			go ensureLinuxDeps()
		}
		fimPaths := []string{
			get_paths(1),
			get_paths(2),
			"/etc/ssh",
			"/etc/sudoers.d",
			"/usr/local/bin",
		}
		if home, err := os.UserHomeDir(); err == nil {
			fimPaths = append(fimPaths, filepath.Join(home, ".ssh"))
		}
		for _, wp := range fimPaths {
			if strings.TrimSpace(wp) != "" {
				if _, err := os.Stat(wp); err == nil {
					go monitorFiles(agentID, wp)
				}
			}
		}

		go p.monitorProcesses(agentID)
		go p.monitorNetworkConnections(agentID)
		go p.monitorDNS(agentID)
		go p.subscribeCommands(agentID)
		go p.Getcommand(agentID)
		go p.monitorUSBDevices(agentID)
		go p.detectSuspiciousProcesses(agentID)
		go p.monitorPersistence(agentID)
		go p.monitorUserBehavior(agentID)
		go p.monitorHealth(agentID)
	}

	<-p.exit
}

// File Monitoring Functions
func monitorFiles(agentID, path string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Printf("Failed to initialize file watcher: %v\n", err)
		return
	}
	defer watcher.Close()

	// Watch directory recursively
	err = filepath.Walk(path, func(subPath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return watcher.Add(subPath)
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Failed to watch directory %s: %v\n", path, err)
		return
	}

	var processedFiles = make(map[string]time.Time)
	for {
		select {
		case event := <-watcher.Events:

			if event.Op&fsnotify.Create == fsnotify.Create || event.Op&fsnotify.Write == fsnotify.Write {
				severity := determineSeverity(event)
				if lastProcessed, exists := processedFiles[event.Name]; exists && time.Since(lastProcessed) < time.Second {
					continue // Skip logging if event is too recent
				}
				fileHash := computeFileSHA256(event.Name)
				log := Log{
					AgentID:   agentID,
					Timestamp: time.Now().Format(time.RFC3339),
					Event:     "file_event",
					Details:   fmt.Sprintf("File event: %s on %s", event.Op, event.Name),
					Severity:  severity,
					AdditionalData: map[string]interface{}{
						"path":   event.Name,
						"op":     event.Op.String(),
						"sha256": fileHash,
					},
				}

				sendLog(log)
				processedFiles[event.Name] = time.Now()
			}
		case err := <-watcher.Errors:
			fmt.Printf("Error watching files: %v\n", err)
		}
	}
}

// Process Monitoring Functions
func (p *Program) monitorProcesses(agentID string) {
	seenPIDs := make(map[int32]int64) // pid -> createTime

	// Seed initial processes so we don't flood on startup
	if procs, err := process.Processes(); err == nil {
		for _, proc := range procs {
			if ct, err := proc.CreateTime(); err == nil {
				seenPIDs[proc.Pid] = ct
			}
		}
	}

	for {
		time.Sleep(2 * time.Second)
		processes, err := process.Processes()
		if err != nil {
			continue
		}

		for _, proc := range processes {
			createTime, err := proc.CreateTime()
			if err != nil {
				continue
			}

			if prevCT, exists := seenPIDs[proc.Pid]; exists && prevCT == createTime {
				continue
			}
			seenPIDs[proc.Pid] = createTime

			name, _ := proc.Name()
			cmdline, _ := proc.Cmdline()
			username, _ := proc.Username()
			ppid, _ := proc.Ppid()
			exePath, _ := proc.Exe()

			sev := "low"
			if strings.HasPrefix(exePath, "/tmp/") || strings.HasPrefix(exePath, "/dev/shm/") {
				sev = "high"
			}

			log := Log{
				AgentID:   agentID,
				Timestamp: time.Now().Format(time.RFC3339),
				Event:     "process_created",
				Details:   fmt.Sprintf("New process: %s (PID: %d, PPID: %d, User: %s) %s", name, proc.Pid, ppid, username, cmdline),
				Severity:  sev,
				AdditionalData: map[string]interface{}{
					"process_name": name,
					"pid":          proc.Pid,
					"ppid":         ppid,
					"exe":          exePath,
					"command":      cmdline,
					"user":         username,
				},
			}
			sendLog(log)
		}
	}
}

// Network Monitoring Functions
func (p *Program) monitorNetworkConnections(agentID string) {
	cache := newEventCache()
	localNetworks := getLocalNetworks()

	interfaces, err := net.Interfaces()
	if err != nil {
		fmt.Printf("Failed to get network interfaces: %v\n", err)
		return
	}

	for _, iface := range interfaces {
		go func(interfaceName string) {
			handle, err := pcap.OpenLive(interfaceName, 1600, true, pcap.BlockForever)
			if err != nil {
				return
			}
			defer handle.Close()

			packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
			for packet := range packetSource.Packets() {
				networkLayer := packet.NetworkLayer()
				if networkLayer == nil {
					continue
				}

				srcIP := networkLayer.NetworkFlow().Src().String()
				dstIP := networkLayer.NetworkFlow().Dst().String()

				// Skip localhost and internal network traffic
				if isInternalTraffic(srcIP, dstIP, localNetworks) {
					continue

				}

				// Create a unique key for this connection
				connKey := fmt.Sprintf("%s_%s", srcIP, dstIP)
				if cache.shouldLog(connKey) {
					connection := NetworkConnection{
						SourceIP: srcIP,
						DestIP:   dstIP,
					}

					log := Log{
						AgentID:        agentID,
						Timestamp:      time.Now().Format(time.RFC3339),
						Event:          "external_network_connection",
						Details:        fmt.Sprintf("External connection: %s -> %s", srcIP, dstIP),
						AdditionalData: connection,
					}
					sendLog(log)
				}
			}
		}(iface.Name)
	}
}

// function to get local networks
func getLocalNetworks() []*net.IPNet {
	var networks []*net.IPNet
	interfaces, err := net.Interfaces()
	if err != nil {
		return networks
	}

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				networks = append(networks, ipnet)
			}
		}
	}

	return networks
}

// function to check if traffic is internal
func isInternalTraffic(srcIP, dstIP string, localNetworks []*net.IPNet) bool {
	// Check if it's localhost traffic
	if srcIP == "127.0.0.1" || dstIP == "127.0.0.1" ||
		srcIP == "::1" || dstIP == "::1" {
		return true
	}

	src := net.ParseIP(srcIP)
	dst := net.ParseIP(dstIP)

	// Check if both IPs are in local networks
	for _, network := range localNetworks {
		if network.Contains(src) && network.Contains(dst) {
			return true
		}
	}

	return false
}

// DNS Monitoring Functions
func (p *Program) monitorDNS(agentID string) {
	interfaces, err := pcap.FindAllDevs()
	if err != nil {
		fmt.Printf("Failed to get network interfaces: %v\n", err)
		return
	}

	for _, iface := range interfaces {
		go func(device string) {
			handle, err := pcap.OpenLive(device, 1600, true, pcap.BlockForever)
			if err != nil {
				return
			}
			defer handle.Close()

			err = handle.SetBPFFilter("udp and port 53")
			if err != nil {
				return
			}

			packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
			for packet := range packetSource.Packets() {
				dnsLayer := packet.Layer(layers.LayerTypeDNS)
				if dnsLayer == nil {
					continue
				}

				dns, _ := dnsLayer.(*layers.DNS)
				if !dns.QR {
					for _, question := range dns.Questions {
						query := DNSQuery{
							Domain:    string(question.Name),
							QueryType: question.Type.String(),
							Timestamp: time.Now(),
						}

						if isSuspiciousDomain(string(question.Name)) {
							log := Log{
								AgentID:        agentID,
								Timestamp:      time.Now().Format(time.RFC3339),
								Event:          "suspicious_dns_query",
								Details:        fmt.Sprintf("Suspicious DNS query: %s", string(question.Name)),
								Severity:       "medium",
								AdditionalData: query,
							}
							sendLog(log)
						}
					}
				}
			}
		}(iface.Name)
	}
}

// Helper Functions

func generateAgentID() string {
	if AgentID != "" {
		return AgentID
	}
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown-agent"
	}
	return fmt.Sprintf("agent-%s", hostname)
}





//Combine this filepaths function

// 1=Downloads 2 = Desktop
func get_paths(pt int) string {

	if pt == 1 {
		home, err := os.UserHomeDir()

		if err != nil {
			return " "
		}

		return filepath.Join(home, "Downloads")
	} else if pt == 2 {

		home, err := os.UserHomeDir()

		if err != nil {
			return " "
		}

		return filepath.Join(home, "Desktop")
	} else {
		return " "
	}

}

func determineSeverity(event fsnotify.Event) string {
	ext := strings.ToLower(filepath.Ext(event.Name))
	suspiciousExts := map[string]bool{
		".exe": true, ".dll": true, ".ps1": true,
		".bat": true, ".cmd": true, ".scr": true,
	}
	if suspiciousExts[ext] && (event.Op&fsnotify.Write == fsnotify.Write ||
		event.Op&fsnotify.Create == fsnotify.Create) {
		return "high"
	}
	return "low"
}

func isSuspiciousDomain(domain string) bool {
	suspiciousPatterns := []string{
		".xyz", ".top", ".pw", "pastebin.com",
		"raw.githubusercontent.com", ".bit", ".onion",
	}

	domainLower := strings.ToLower(domain)
	for _, pattern := range suspiciousPatterns {
		if strings.Contains(domainLower, pattern) {
			return true
		}
	}

	if isRandomLookingDomain(domain) {
		return true
	}

	return false
}

func isRandomLookingDomain(domain string) bool {
	consonantCount := 0
	numberCount := 0
	domain = strings.ToLower(domain)

	for _, char := range domain {
		if char >= '0' && char <= '9' {
			numberCount++
		}
		if strings.ContainsRune("bcdfghjklmnpqrstvwxz", char) {
			consonantCount++
			if consonantCount > 4 {
				return true
			}
		} else {
			consonantCount = 0
		}
	}

	return numberCount > 5
}

// Detect suspicious processes (deduplicated with eventCache)
func (p *Program) detectSuspiciousProcesses(agentID string) {
	cache := newEventCache()
	for {
		processes, _ := process.Processes()
		for _, proc := range processes {
			name, err := proc.Name()
			if err != nil {
				continue
			}

			cmdline, _ := proc.Cmdline()

			for _, suspiciousName := range suspiciousProcessNames {
				if strings.Contains(strings.ToLower(name), suspiciousName) {
					key := fmt.Sprintf("proc_%d_%s", proc.Pid, suspiciousName)
					if !cache.shouldLog(key) {
						continue
					}
					suspicious := SuspiciousProcess{
						PID:         proc.Pid,
						Name:        name,
						CommandLine: cmdline,
					}
					sendLog(Log{
						AgentID:        agentID,
						Timestamp:      time.Now().Format(time.RFC3339),
						Event:          "suspicious_process",
						Details:        fmt.Sprintf("Suspicious process detected: %s (PID: %d)", name, proc.Pid),
						Severity:       "critical",
						AdditionalData: suspicious,
					})
				}
			}

			for _, pattern := range suspiciousCommandPatterns {
				if strings.Contains(strings.ToLower(cmdline), pattern) {
					key := fmt.Sprintf("cmd_%d_%s", proc.Pid, pattern)
					if !cache.shouldLog(key) {
						continue
					}
					sendLog(Log{
						AgentID:   agentID,
						Timestamp: time.Now().Format(time.RFC3339),
						Event:     "suspicious_commandline",
						Details:   fmt.Sprintf("Suspicious command line in process %s (PID: %d): %s", name, proc.Pid, cmdline),
						Severity:  "high",
					})
				}
			}
		}
		time.Sleep(10 * time.Second)
	}
}

// monitorPersistence watches systemd units, cron jobs, and authorized_keys for tampering.
func (p *Program) monitorPersistence(agentID string) {
	hashes := make(map[string]string)
	watchTargets := []string{
		"/etc/crontab",
		"/etc/ld.so.preload",
		"/etc/sudoers",
	}
	if home, err := os.UserHomeDir(); err == nil {
		watchTargets = append(watchTargets, filepath.Join(home, ".ssh/authorized_keys"), filepath.Join(home, ".bashrc"))
	}

	collectFiles := func() []string {
		var files []string
		files = append(files, watchTargets...)
		for _, dir := range []string{"/etc/cron.d", "/etc/systemd/system"} {
			if matches, err := filepath.Glob(filepath.Join(dir, "*")); err == nil {
				files = append(files, matches...)
			}
		}
		return files
	}

	// Baseline hashes
	for _, f := range collectFiles() {
		if h := computeFileSHA256(f); h != "" {
			hashes[f] = h
		}
	}

	for {
		time.Sleep(15 * time.Second)
		for _, f := range collectFiles() {
			h := computeFileSHA256(f)
			if h == "" {
				continue
			}
			prev, exists := hashes[f]
			if !exists {
				hashes[f] = h
				sendLog(Log{
					AgentID:   agentID,
					Timestamp: time.Now().Format(time.RFC3339),
					Event:     "persistence_change",
					Details:   fmt.Sprintf("New persistence file detected: %s (SHA256: %s)", f, h),
					Severity:  "high",
					AdditionalData: map[string]string{"path": f, "sha256": h, "change": "created"},
				})
			} else if prev != h {
				hashes[f] = h
				sendLog(Log{
					AgentID:   agentID,
					Timestamp: time.Now().Format(time.RFC3339),
					Event:     "persistence_change",
					Details:   fmt.Sprintf("Persistence file modified: %s (SHA256: %s)", f, h),
					Severity:  "high",
					AdditionalData: map[string]string{"path": f, "sha256": h, "change": "modified"},
				})
			}
		}
	}
}

// Monitor is any usb devices are plugged in
func (p *Program) monitorUSBDevices(agentID string) {
	cache := newEventCache()
	lastDevices := make(map[string]bool)

	for {
		var devices []string
		var err error

		if runtime.GOOS == "linux" {
			// Only monitor actual USB storage devices
			devices, err = filepath.Glob("/sys/block/sd*/removable")
		} else if runtime.GOOS == "windows" {
			cmd := exec.Command("wmic", "diskdrive", "where", "InterfaceType='USB'", "get", "DeviceID")
			output, err := cmd.Output()
			if err == nil {
				devices = strings.Split(string(output), "\n")
			}
		}

		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}

		currentDevices := make(map[string]bool)
		for _, device := range devices {

			mainDevice := strings.Split(device, ":")[0]
			currentDevices[mainDevice] = true

			if !lastDevices[mainDevice] {
				eventKey := fmt.Sprintf("usb_%s", mainDevice)
				if cache.shouldLog(eventKey) {
					if isUSBAllowed(agentID, mainDevice) {
						sendLog(Log{
							AgentID:   agentID,
							Timestamp: time.Now().Format(time.RFC3339),
							Event:     "usb_storage_connected",
							Details:   fmt.Sprintf("Allowlisted USB storage device connected: %s", mainDevice),
							Severity:  "low",
						})
					} else {
						// Attempt to unmount non-allowlisted USB drive
						if runtime.GOOS == "linux" {
							devName := filepath.Base(filepath.Dir(mainDevice))
							exec.Command("bash", "-c", fmt.Sprintf("umount /dev/%s* 2>/dev/null || true", devName)).Run()
						}
						sendLog(Log{
							AgentID:   agentID,
							Timestamp: time.Now().Format(time.RFC3339),
							Event:     "usb_storage_connected",
							Details:   fmt.Sprintf("Blocked non-allowlisted USB storage device: %s", mainDevice),
							Severity:  "high",
						})
					}
				}
			}
		}

		lastDevices = currentDevices
		time.Sleep(5 * time.Second)
	}
}

// NOtify if a user logs in
func (p *Program) monitorUserBehavior(agentID string) {
	lastLoginCheck := time.Now()

	for {
		processes, _ := process.Processes()
		for _, proc := range processes {
			name, err := proc.Name()
			if err != nil {
				continue
			}

			if name == "login" || name == "sshd" {
				createTime, err := proc.CreateTime()
				if err != nil {
					continue
				}

				procCreateTime := time.Unix(createTime/1000, 0)
				if procCreateTime.After(lastLoginCheck) {
					username, _ := proc.Username()
					log := Log{
						AgentID:   agentID,
						Timestamp: time.Now().Format(time.RFC3339),
						Event:     "user_login",
						Details:   fmt.Sprintf("New login detected for user: %s", username),
						Severity:  "medium",
					}
					sendLog(log)
				}
			}
		}

		lastLoginCheck = time.Now()
		time.Sleep(30 * time.Second)
	}
}

// Ping server healthcheck endpoint with live system telemetry
func (p *Program) monitorHealth(agentid string) {
	sendHeartbeat := func() {
		payload := collectTelemetry(agentid)
		data, err := json.Marshal(payload)
		if err != nil {
			return
		}
		req, err := http.NewRequest(http.MethodPost, ServerURL+"/health?agent_id="+agentid, bytes.NewBuffer(data))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		if AgentKey != "" {
			req.Header.Set("X-Agent-Key", AgentKey)
		}
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
		}
	}

	sendHeartbeat()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sendHeartbeat()
		case <-p.exit:
			return
		}
	}
}

/////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
//RUN COMMANDS RETRIEVE FROM SERVER
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// subscribeCommands listens for instant commands over SSE.
func (p *Program) subscribeCommands(agentid string) {
	for {
		select {
		case <-p.exit:
			return
		default:
		}

		req, err := http.NewRequest(http.MethodGet, eventsCmdURL+"?agent_id="+agentid, nil)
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
		var eventType string
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "event:") {
				eventType = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			} else if strings.HasPrefix(line, "data:") && eventType == "command" {
				raw := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
				var cmd Command
				if err := json.Unmarshal([]byte(raw), &cmd); err == nil && cmd.Command != "" {
					go p.executeAgentCommand(agentid, cmd)
				}
				eventType = ""
			}
		}
		resp.Body.Close()
		time.Sleep(3 * time.Second)
	}
}

func (p *Program) Getcommand(agentid string) {
	ticker := time.NewTicker(5 * time.Second) // Fallback polling alongside SSE
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			u := fmt.Sprintf("%s?agent_id=%s", commandURL, agentid)
			req, err := http.NewRequest(http.MethodGet, u, nil)
			if err != nil {
				continue
			}
			if AgentKey != "" {
				req.Header.Set("X-Agent-Key", AgentKey)
			}

			client := &http.Client{Timeout: 10 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				log.Printf("Failed to get command: %v", err)
				continue
			}

			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				log.Printf("Failed to read command: %v", err)
				continue
			}

			var response Response
			if err := json.Unmarshal(body, &response); err != nil {
				log.Printf("Failed to unmarshal command: %v", err)
				continue
			}

			for _, command := range response.Data {
				if command.Command != "" {
					p.executeAgentCommand(agentid, command)
				}
			}
		case <-p.exit:
			return
		}
	}
}

func (p *Program) executeAgentCommand(agentid string, command Command) {
	// Check for special commands
	if command.Command == "snap" || command.Command == "screenshot" {
		screenshotPath, err := takeScreenshot(agentid)
		if err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Failed to take screenshot: %v", err)})
			return
		}
		if err = sendScreenshot(agentid, screenshotPath); err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Failed to send screenshot: %v", err)})
		} else {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Screenshot captured and uploaded"})
		}
		os.Remove(screenshotPath)
		return
	}

	if command.Command == "record-screen" || strings.HasPrefix(command.Command, "record-screen ") {
		secs := 10
		if parts := strings.Fields(command.Command); len(parts) >= 2 {
			if parsed, err := strconv.Atoi(parts[1]); err == nil && parsed > 0 && parsed <= 120 {
				secs = parsed
			}
		}
		msg := recordScreenAndUpload(agentid, secs)
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if command.Command == "browse" || strings.HasPrefix(command.Command, "browse ") {
		targetDir := currentWorkingDir
		if strings.HasPrefix(command.Command, "browse ") {
			targetDir = strings.TrimSpace(strings.TrimPrefix(command.Command, "browse "))
			if targetDir == "" {
				targetDir = currentWorkingDir
			}
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: listDirectoryJSON(targetDir)})
		return
	}

	if command.Command == "send" {
		output, err := sendFilesFromCurrentDirectory(agentid)
		if err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Error sending files: %v", err)})
			return
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: output})
		return
	}

	if command.Command == "ps" || command.Command == "processes" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: getProcessListJSON()})
		return
	}

	if command.Command == "sockets" || command.Command == "netstat" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: getSocketsJSON()})
		return
	}

	if strings.HasPrefix(command.Command, "kill ") {
		pidStr := strings.TrimSpace(strings.TrimPrefix(command.Command, "kill "))
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Invalid PID: " + pidStr})
			return
		}
		if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Failed to kill PID %d: %v", pid, err)})
		} else {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Terminated process PID %d (SIGKILL)", pid)})
		}
		return
	}

	if strings.HasPrefix(command.Command, "suspend ") {
		pidStr := strings.TrimSpace(strings.TrimPrefix(command.Command, "suspend "))
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Invalid PID: " + pidStr})
			return
		}
		if err := syscall.Kill(pid, syscall.SIGSTOP); err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Failed to suspend PID %d: %v", pid, err)})
		} else {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Suspended process PID %d (SIGSTOP)", pid)})
		}
		return
	}

	if strings.HasPrefix(command.Command, "resume ") {
		pidStr := strings.TrimSpace(strings.TrimPrefix(command.Command, "resume "))
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Invalid PID: " + pidStr})
			return
		}
		if err := syscall.Kill(pid, syscall.SIGCONT); err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Failed to resume PID %d: %v", pid, err)})
		} else {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Resumed process PID %d (SIGCONT)", pid)})
		}
		return
	}

	if command.Command == "isolate-host" {
		msg := isolateHostNetwork()
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if command.Command == "unisolate-host" {
		msg := unisolateHostNetwork()
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if command.Command == "reboot" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Rebooting endpoint..."})
		exec.Command("systemctl", "reboot").Run()
		exec.Command("shutdown", "-r", "now").Run()
		return
	}

	if command.Command == "shutdown" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Shutting down endpoint..."})
		exec.Command("systemctl", "poweroff").Run()
		exec.Command("shutdown", "-h", "now").Run()
		return
	}

	if command.Command == "lock-screen" {
		out, err := exec.Command("loginctl", "lock-sessions").CombinedOutput()
		msg := "Screen locked"
		if err != nil {
			msg = fmt.Sprintf("Lock failed: %v %s", err, string(out))
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if strings.HasPrefix(command.Command, "notify ") {
		text := strings.TrimSpace(strings.TrimPrefix(command.Command, "notify "))
		out, err := exec.Command("notify-send", "Silo Admin", text).CombinedOutput()
		msg := "Notification sent"
		if err != nil {
			msg = fmt.Sprintf("Notification failed: %v %s", err, string(out))
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if strings.HasPrefix(command.Command, "block-ip ") {
		ip := strings.TrimSpace(strings.TrimPrefix(command.Command, "block-ip "))
		exec.Command("iptables", "-I", "INPUT", "1", "-s", ip, "-j", "DROP").Run()
		out, err := exec.Command("iptables", "-I", "OUTPUT", "1", "-d", ip, "-j", "DROP").CombinedOutput()
		msg := fmt.Sprintf("Blocked IP %s (INPUT/OUTPUT)", ip)
		if err != nil {
			msg = fmt.Sprintf("Failed to block %s: %v %s", ip, err, string(out))
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if strings.HasPrefix(command.Command, "unblock-ip ") {
		ip := strings.TrimSpace(strings.TrimPrefix(command.Command, "unblock-ip "))
		exec.Command("iptables", "-D", "INPUT", "-s", ip, "-j", "DROP").Run()
		exec.Command("iptables", "-D", "OUTPUT", "-d", ip, "-j", "DROP").Run()
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Unblocked IP %s", ip)})
		return
	}

	if command.Command == "services" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: getLinuxServicesJSON()})
		return
	}

	if command.Command == "software-inventory" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: getLinuxSoftwareJSON()})
		return
	}

	if strings.HasPrefix(command.Command, "install-pkg ") {
		pkg := strings.TrimSpace(strings.TrimPrefix(command.Command, "install-pkg "))
		var out []byte
		var err error
		if strings.HasPrefix(pkg, "http://") || strings.HasPrefix(pkg, "https://") {
			tmp := "/tmp/silo-pkg.deb"
			fetchFileFromServer(pkg, tmp)
			out, err = exec.Command("bash", "-c", "DEBIAN_FRONTEND=noninteractive dpkg -i "+tmp+" || apt-get install -f -y").CombinedOutput()
			_ = os.Remove(tmp)
		} else {
			out, err = exec.Command("bash", "-c", "DEBIAN_FRONTEND=noninteractive apt-get install -y "+pkg).CombinedOutput()
		}
		msg := fmt.Sprintf("Installed %s:\n%s", pkg, string(out))
		if err != nil {
			msg = fmt.Sprintf("Install failed: %v\n%s", err, string(out))
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if command.Command == "update-system" {
		out, err := exec.Command("bash", "-c", "apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get upgrade -y").CombinedOutput()
		msg := "System updated:\n" + string(out)
		if err != nil {
			msg = fmt.Sprintf("Update failed: %v\n%s", err, string(out))
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if command.Command == "update-agent" {
		msg := selfUpdateLinuxAgent(agentid)
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if command.Command == "lost-mode-on" {
		isLostMode = true
		exec.Command("loginctl", "lock-sessions").Run()
		if p, err := takeScreenshot(agentid); err == nil {
			_ = sendScreenshot(agentid, p)
			_ = os.Remove(p)
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Lost Mode ENABLED: screen locked and screenshot captured"})
		return
	}

	if command.Command == "lost-mode-off" {
		isLostMode = false
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Lost Mode DISABLED"})
		return
	}

	if command.Command == "remote-wipe CONFIRM" {
		home, _ := os.UserHomeDir()
		wiped := []string{}
		for _, sub := range []string{"Documents", "Downloads", ".ssh"} {
			target := filepath.Join(home, sub)
			if err := os.RemoveAll(target); err == nil {
				wiped = append(wiped, target)
			}
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Remote wipe executed on: " + strings.Join(wiped, ", ")})
		return
	}

	if command.Command == "users" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: getLinuxUsersJSON()})
		return
	}

	if strings.HasPrefix(command.Command, "disable-user ") {
		usr := strings.TrimSpace(strings.TrimPrefix(command.Command, "disable-user "))
		out, err := exec.Command("usermod", "-L", usr).CombinedOutput()
		msg := fmt.Sprintf("Locked user account: %s", usr)
		if err != nil {
			msg = fmt.Sprintf("Failed to lock %s: %v %s", usr, err, string(out))
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if command.Command == "check-compliance" {
		payload := collectTelemetry(agentid)
		sendJSONWithKey(ServerURL+"/health?agent_id="+agentid, payload)
		b, _ := json.Marshal(payload)
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: string(b)})
		return
	}

	if command.Command == "scan-lan" {
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: scanLANDevicesJSON()})
		return
	}

	if command.Command == "scan" || strings.HasPrefix(command.Command, "scan ") {
		dir := "/tmp"
		if strings.HasPrefix(command.Command, "scan ") {
			d := strings.TrimSpace(strings.TrimPrefix(command.Command, "scan "))
			if d != "" {
				dir = d
			}
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: scanDirectoryForMalware(agentid, dir)})
		return
	}

	if command.Command == "screen-stream-start" {
		go startLinuxScreenStream(agentid)
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Live screen stream started (auto-stops after 60s)"})
		return
	}

	if command.Command == "screen-stream-stop" {
		screenStreamMu.Lock()
		screenStreaming = false
		screenStreamMu.Unlock()
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Live screen stream stopped"})
		return
	}

	if command.Command == "pty-start" {
		msg := startLinuxPTY(agentid)
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if strings.HasPrefix(command.Command, "pty-input ") {
		b64 := strings.TrimPrefix(command.Command, "pty-input ")
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			raw = []byte(b64 + "\n")
		}
		ptyMu.Lock()
		if ptyStdin != nil {
			_, _ = ptyStdin.Write(raw)
		}
		ptyMu.Unlock()
		return
	}

	if command.Command == "pty-stop" {
		stopLinuxPTY()
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Interactive session closed"})
		return
	}

	if strings.HasPrefix(command.Command, "service-start ") || strings.HasPrefix(command.Command, "service-stop ") || strings.HasPrefix(command.Command, "service-restart ") {
		parts := strings.Fields(command.Command)
		if len(parts) < 2 {
			return
		}
		action := strings.TrimPrefix(parts[0], "service-")
		svcName := parts[1]
		out, err := exec.Command("systemctl", action, svcName).CombinedOutput()
		msg := fmt.Sprintf("Service %s: %s ok", svcName, action)
		if err != nil {
			msg = fmt.Sprintf("Service %s %s failed: %v %s", svcName, action, err, string(out))
		}
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if strings.HasPrefix(command.Command, "fetch ") {
		parts := strings.Fields(strings.TrimPrefix(command.Command, "fetch "))
		if len(parts) < 1 {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Usage: fetch <url> [dest_path]"})
			return
		}
		fileURL := parts[0]
		destPath := filepath.Join(currentWorkingDir, filepath.Base(fileURL))
		if len(parts) >= 2 {
			destPath = parts[1]
		}
		msg := fetchFileFromServer(fileURL, destPath)
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: msg})
		return
	}

	if strings.HasPrefix(command.Command, "restore ") {
		parts := strings.Fields(strings.TrimPrefix(command.Command, "restore "))
		if len(parts) < 2 {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: "Usage: restore <quarantine_path> <original_path> [mode]"})
			return
		}
		qPath, origPath := parts[0], parts[1]
		mode := os.FileMode(0644)
		if len(parts) >= 3 {
			if parsed, err := strconv.ParseUint(parts[2], 8, 32); err == nil {
				mode = os.FileMode(parsed)
			}
		}
		if err := os.Rename(qPath, origPath); err != nil {
			sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Failed to restore %s: %v", origPath, err)})
			return
		}
		os.Chmod(origPath, mode)
		sendOutput(Output{AgentID: agentid, Given_command: command.Command, Output: fmt.Sprintf("Restored %s with mode %o", origPath, mode)})
		return
	}

			// Check for "cd" command to change directory
			if strings.HasPrefix(command.Command, "cd ") {
				// Extract the directory path
				dirPath := strings.TrimPrefix(command.Command, "cd ")
				dirPath = strings.TrimSpace(dirPath)

				// Handle special cases
				if dirPath == "~" {
					// Get home directory
					homeDir, err := os.UserHomeDir()
					if err != nil {
						out := Output{
							AgentID:       agentid,
							Given_command: command.Command,
							Output:        fmt.Sprintf("Error: Failed to get home directory: %v", err),
						}
						sendOutput(out)
						return
					}
					dirPath = homeDir
				}

				// If relative path, make it absolute based on current directory
				if !filepath.IsAbs(dirPath) {
					dirPath = filepath.Join(currentWorkingDir, dirPath)
				}

				// Check if directory exists
				fileInfo, err := os.Stat(dirPath)
				if err != nil {
					out := Output{
						AgentID:       agentid,
						Given_command: command.Command,
						Output:        fmt.Sprintf("Error: %v", err),
					}
					sendOutput(out)
					return
				}

				// Check if it's a directory
				if !fileInfo.IsDir() {
					out := Output{
						AgentID:       agentid,
						Given_command: command.Command,
						Output:        fmt.Sprintf("Error: %s is not a directory", dirPath),
					}
					sendOutput(out)
					return
				}

				// Change the current working directory
				currentWorkingDir = dirPath

				// Send success output
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        fmt.Sprintf("Changed directory to: %s", currentWorkingDir),
				}
				sendOutput(out)
				return
			}

			// Check for "pwd" command to show current directory
			if command.Command == "pwd" {
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        currentWorkingDir,
				}
				sendOutput(out)
				return
			}

			// Check if this is a sudo command with a password
			if strings.HasPrefix(command.Command, "sudo ") && command.Arguments != "" {
				// Execute sudo command with password
				output, err := executeSudoCommand(command.Command, command.Arguments)
				if err != nil {
					log.Printf("Failed to execute sudo command: %v", err)

					// Send error as output
					out := Output{
						AgentID:       agentid,
						Given_command: command.Command,
						Output:        fmt.Sprintf("Error: %v", err),
					}
					sendOutput(out)
					return
				}

				// Send the output
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        output,
				}
				sendOutput(out)
				return
			}

			// Check for "download" command to send a specific file
			if strings.HasPrefix(command.Command, "download ") {
				fileName := strings.TrimPrefix(command.Command, "download ")
				fileName = strings.TrimSpace(fileName)
				if !filepath.IsAbs(fileName) {
					fileName = filepath.Join(currentWorkingDir, fileName)
				}
				err := sendFileToServer(agentid, fileName)
				msg := fmt.Sprintf("Downloaded %s successfully", fileName)
				if err != nil {
					msg = fmt.Sprintf("Failed to download %s: %v", fileName, err)
				}
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        msg,
				}
				sendOutput(out)
				return
			}

			// Check for "chrome-history"
			if command.Command == "chrome-history" {
				homeDir, _ := os.UserHomeDir()
				historyPath := filepath.Join(homeDir, ".config/google-chrome/Default/History")
				
				// Copy the DB to a temp file first because Chrome locks it
				tmpfile, _ := ioutil.TempFile("", "chrome-history-*.sqlite")
				input, _ := ioutil.ReadFile(historyPath)
				ioutil.WriteFile(tmpfile.Name(), input, 0644)
				
				err := sendFileToServer(agentid, tmpfile.Name())
				msg := "Extracted Chrome History"
				if err != nil {
					msg = fmt.Sprintf("Failed to extract Chrome History. It might not exist: %v", err)
				}
				os.Remove(tmpfile.Name())

				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        msg,
				}
				sendOutput(out)
				return
			}

			// Check for "webcam"
			if command.Command == "webcam" {
				tmpfile, _ := ioutil.TempFile("", "webcam-*.jpg")
				tmpfile.Close()
				cmd := exec.Command("fswebcam", "-r", "1280x720", "--no-banner", tmpfile.Name())
				err := cmd.Run()
				msg := "Webcam snapshot taken"
				if err != nil {
					msg = fmt.Sprintf("Failed to take webcam snapshot. Is fswebcam installed? %v", err)
				} else {
					errSend := sendFileToServer(agentid, tmpfile.Name())
					if errSend != nil {
						msg = fmt.Sprintf("Snapshot taken but failed to upload: %v", errSend)
					}
				}
				os.Remove(tmpfile.Name())
				
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        msg,
				}
				sendOutput(out)
				return
			}

			// Check for "delete" and "isolate"
			if strings.HasPrefix(command.Command, "delete ") {
				fileName := strings.TrimPrefix(command.Command, "delete ")
				fileName = strings.TrimSpace(fileName)
				if !filepath.IsAbs(fileName) {
					fileName = filepath.Join(currentWorkingDir, fileName)
				}
				err := os.Remove(fileName)
				msg := fmt.Sprintf("Deleted %s", fileName)
				if err != nil {
					msg = fmt.Sprintf("Failed to delete %s: %v", fileName, err)
				}
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        msg,
				}
				sendOutput(out)
				return
			}

			if strings.HasPrefix(command.Command, "isolate ") {
				fileName := strings.TrimPrefix(command.Command, "isolate ")
				fileName = strings.TrimSpace(fileName)
				if !filepath.IsAbs(fileName) {
					fileName = filepath.Join(currentWorkingDir, fileName)
				}

				fileHash := computeFileSHA256(fileName)
				origMode := "0644"
				if info, statErr := os.Stat(fileName); statErr == nil {
					origMode = fmt.Sprintf("%04o", info.Mode().Perm())
				}

				isolatedName := fileName + ".isolated"
				err := os.Rename(fileName, isolatedName)
				var msg string
				if err != nil {
					msg = fmt.Sprintf("Failed to isolate %s: %v", fileName, err)
				} else {
					os.Chmod(isolatedName, 0000)
					recordQuarantineOnServer(agentid, fileName, isolatedName, fileHash, origMode)
					msg = fmt.Sprintf("Isolated %s to %s (SHA256: %s, permissions: 000)", fileName, isolatedName, fileHash)
				}
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        msg,
				}
				sendOutput(out)
				return
			}

			// Execute regular command with the correct working directory
			cmd := exec.Command("bash", "-c", command.Command)
			cmd.Dir = currentWorkingDir // Set the working directory for the command
			output, err := cmd.CombinedOutput()
			if err != nil {
				log.Printf("Failed to execute command: %v", err)

				// Send error as output
				out := Output{
					AgentID:       agentid,
					Given_command: command.Command,
					Output:        fmt.Sprintf("Error: %v\n%s", err, string(output)),
				}
				sendOutput(out)
				return
			}

			// Prepare and send output
			out := Output{
				AgentID:       agentid,
				Given_command: command.Command,
				Output:        string(output),
			}
			sendOutput(out)

			log.Printf("Command output: %s", string(output))
}

// Update the sendFilesFromCurrentDirectory function to use the tracked directory
func sendFilesFromCurrentDirectory(agentID string) (string, error) {
	// Use the current working directory
	files, err := ioutil.ReadDir(currentWorkingDir)
	if err != nil {
		return "", fmt.Errorf("failed to read directory: %v", err)
	}

	// Count of successfully sent files
	sentCount := 0
	failedFiles := []string{}

	// Send each file
	for _, file := range files {
		// Skip directories and very large files
		if file.IsDir() || file.Size() > 50*1024*1024 { // Skip files larger than 50MB
			continue
		}

		filePath := filepath.Join(currentWorkingDir, file.Name())
		err := sendFileToServer(agentID, filePath)
		if err != nil {
			failedFiles = append(failedFiles, file.Name())
			log.Printf("Failed to send file %s: %v", file.Name(), err)
		} else {
			sentCount++
		}
	}

	// Prepare result message
	result := fmt.Sprintf("Successfully sent %d files from %s\n", sentCount, currentWorkingDir)
	if len(failedFiles) > 0 {
		result += fmt.Sprintf("Failed to send %d files: %s", len(failedFiles), strings.Join(failedFiles, ", "))
	}

	return result, nil
}

// Update executeSudoCommand to use the current working directory
func executeSudoCommand(command, password string) (string, error) {
	cmd := exec.Command("bash", "-c", command)
	cmd.Dir = currentWorkingDir // Set the working directory

	// Get stdin pipe
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("failed to get stdin pipe: %v", err)
	}

	// Get stdout and stderr pipes
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Start the command
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start command: %v", err)
	}

	// Write the password to stdin
	io.WriteString(stdin, password+"\n")
	stdin.Close()

	// Wait for the command to complete
	if err := cmd.Wait(); err != nil {
		return stderr.String(), fmt.Errorf("command failed: %v", err)
	}

	// Return the output
	if stderr.Len() > 0 {
		return stdout.String() + "\n" + stderr.String(), nil
	}
	return stdout.String(), nil
}




//Take a screenshot on the computer itself
func takeScreenshot(agentID string) (string, error) {
	if _, err := exec.LookPath("scrot"); err != nil {
		if _, err2 := exec.LookPath("import"); err2 != nil {
			ensureLinuxDeps()
		}
	}

	tmpfile, err := ioutil.TempFile("", "screenshot-*.png")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %v", err)
	}
	tmpPath := tmpfile.Name()
	tmpfile.Close()
	_ = os.Remove(tmpPath) // remove 0-byte placeholder so older scrot versions don't refuse to overwrite

	// Ensure DISPLAY and XAUTHORITY are set even when running from a root systemd service
	env := os.Environ()
	if os.Getenv("DISPLAY") == "" {
		display := ":0"
		if sockets, err := filepath.Glob("/tmp/.X11-unix/X*"); err == nil && len(sockets) > 0 {
			display = ":" + strings.TrimPrefix(filepath.Base(sockets[0]), "X")
		}
		env = append(env, "DISPLAY="+display)
	}
	if os.Getenv("XAUTHORITY") == "" {
		var candidates []string
		for _, pat := range []string{"/home/*/.Xauthority", "/run/user/*/gdm/Xauthority", "/run/user/*/.mutter-Xwaylandauth*", "/var/run/lightdm/root/*"} {
			if matches, err := filepath.Glob(pat); err == nil {
				candidates = append(candidates, matches...)
			}
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				env = append(env, "XAUTHORITY="+c)
				break
			}
		}
	}

	var lastErr string
	for _, args := range [][]string{
		{"scrot", tmpPath},
		{"import", "-window", "root", tmpPath},
		{"gnome-screenshot", "-f", tmpPath},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = env
		out, runErr := cmd.CombinedOutput()
		if runErr == nil {
			if info, stErr := os.Stat(tmpPath); stErr == nil && info.Size() > 0 {
				return tmpPath, nil
			}
		}
		if runErr != nil {
			lastErr = fmt.Sprintf("%s: %v %s", args[0], runErr, strings.TrimSpace(string(out)))
		}
	}

	_ = os.Remove(tmpPath)
	return "", fmt.Errorf("screenshot failed (%s)", lastErr)
}



//Function to send a sceenshot back to the C2
func sendScreenshot(agentID, screenshotPath string) error {

	file, err := os.Open(screenshotPath)
	if err != nil {
		return fmt.Errorf("failed to open screenshot file: %v", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	err = writer.WriteField("agent_id", agentID)
	if err != nil {
		return fmt.Errorf("failed to write agent ID field: %v", err)
	}

	part, err := writer.CreateFormFile("screenshot", filepath.Base(screenshotPath))
	if err != nil {
		return fmt.Errorf("failed to create form file: %v", err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return fmt.Errorf("failed to copy file to form: %v", err)
	}

	err = writer.Close()
	if err != nil {
		return fmt.Errorf("failed to close writer: %v", err)
	}

	req, err := http.NewRequest("POST", uploadURL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned non-OK status: %s", resp.Status)
	}

	return nil
}











///COMAND MONITORING FUNCTIONS THIS SHIT BREAKS ALL THE TIME 

func removeEmpty(s []string) []string {
	var r []string
	for _, str := range s {
		if str != "" {
			r = append(r, str)
		}
	}
	return r
}

// enrichCommandInfo gathers more details about a command
func enrichCommandInfo(activity *TerminalActivity) {
	cmdlinePath := fmt.Sprintf("/proc/%d/cmdline", activity.ProcessID)
	
	// Check if the process still exists
	if _, err := os.Stat(cmdlinePath); os.IsNotExist(err) {
		fmt.Printf("Process %d no longer exists\n", activity.ProcessID)
		return
	}

	cmdline, err := os.ReadFile(cmdlinePath)
	if err != nil {
		fmt.Printf("Failed to read command line for PID %d: %v\n", activity.ProcessID, err)
		return
	}

	// Split the command line into parts
	parts := strings.Split(string(cmdline), "\x00")
	parts = removeEmpty(parts)

	if len(parts) == 0 {
		return
	}

	// Extract command name from path if needed
	baseName := filepath.Base(parts[0])
	
	if baseName == "sudo" && len(parts) > 1 {
		activity.IsSudo = true
		activity.RealUser = activity.User
		activity.User = "root"
		activity.Command = baseName
		activity.RealCommand = filepath.Base(parts[1])
		if len(parts) > 2 {
			activity.Args = parts[2:]
		} else {
			activity.Args = []string{}
		}
	} else {
		activity.Command = baseName
		if len(parts) > 1 {
			activity.Args = parts[1:]
		} else {
			activity.Args = []string{}
		}
	}

	// Try to get SUDO_USER from environment if available
	environPath := fmt.Sprintf("/proc/%d/environ", activity.ProcessID)
	if _, err := os.Stat(environPath); !os.IsNotExist(err) {
		environ, err := os.ReadFile(environPath)
		if err == nil {
			env := strings.Split(string(environ), "\x00")
			for _, e := range env {
				if strings.HasPrefix(e, "SUDO_USER=") {
					activity.RealUser = strings.TrimPrefix(e, "SUDO_USER=")
					break
				}
			}
		}
	}
}

// monitorProcessEvents uses /proc to monitor for new processes
func (p *Program) monitorProcessEvents(agentID string) {
	// Track processes we've already seen
	seenPIDs := make(map[int]bool)
	cache := newEventCache()

	for {
		// Read all processes from /proc
		procDirs, err := os.ReadDir("/proc")
		if err != nil {
			fmt.Printf("Error reading /proc: %v\n", err)
			time.Sleep(1 * time.Second)
			continue
		}

		for _, dir := range procDirs {
			// Skip non-numeric directories (not processes)
			pid, err := strconv.Atoi(dir.Name())
			if err != nil {
				continue
			}

			// Skip PIDs we've already processed
			if _, seen := seenPIDs[pid]; seen {
				continue
			}

			// Mark this PID as seen
			seenPIDs[pid] = true

			// Read process status to get information
			statusFile := fmt.Sprintf("/proc/%d/status", pid)
			
			// Skip if the process already disappeared
			if _, err := os.Stat(statusFile); os.IsNotExist(err) {
				continue
			}
			
			// Read process information
			statusContent, err := os.ReadFile(statusFile)
			if err != nil {
				continue
			}
			
			// Parse status content
			lines := strings.Split(string(statusContent), "\n")
			var processName string
			var processUID string
			
			for _, line := range lines {
				if strings.HasPrefix(line, "Name:") {
					processName = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
				} else if strings.HasPrefix(line, "Uid:") {
					uidParts := strings.Fields(strings.TrimPrefix(line, "Uid:"))
					if len(uidParts) > 0 {
						processUID = uidParts[0]
					}
				}
			}
			
			// Only process shell commands (bash, sh, zsh, etc.)
			isShell := false
			shellCommands := []string{"bash", "sh", "zsh", "dash", "ksh", "fish"}
			for _, shell := range shellCommands {
				if processName == shell {
					isShell = true
					break
				}
			}
			
			if !isShell {
				continue
			}
			
			// Create a terminal activity object
			username := processUID
			
			// Try to convert UID to username
			if u, err := user.LookupId(processUID); err == nil {
				username = u.Username
			}
			
			activity := &TerminalActivity{
				Command:   processName,
				User:      username,
				ProcessID: pid,
				Timestamp: time.Now(),
			}
			
			// Enrich with additional info
			enrichCommandInfo(activity)
			
			// Create a unique key for deduplication
			cmdKey := fmt.Sprintf("%d_%s_%s", pid, activity.User, activity.Command)
			if activity.RealCommand != "" {
				cmdKey += "_" + activity.RealCommand
			}
			
			if cache.shouldLog(cmdKey) {
				commandStr := activity.Command
				if activity.RealCommand != "" {
					commandStr = fmt.Sprintf("%s (%s %s)", commandStr, activity.RealCommand, strings.Join(activity.Args, " "))
				} else if len(activity.Args) > 0 {
					commandStr = fmt.Sprintf("%s %s", commandStr, strings.Join(activity.Args, " "))
				}
				
				fmt.Printf("Detected terminal command: %s (user: %s)\n", commandStr, activity.User)
				
				log := Log{
					AgentID:        agentID,
					Timestamp:      time.Now().Format(time.RFC3339),
					Event:          "terminal_command",
					Details:        fmt.Sprintf("Terminal command executed: %s", commandStr),
					Severity:       "medium",
					AdditionalData: activity,
				}
				sendLog(log)
			}
		}
		
		// Cleanup old PIDs that no longer exist
		for pid := range seenPIDs {
			procPath := fmt.Sprintf("/proc/%d", pid)
			if _, err := os.Stat(procPath); os.IsNotExist(err) {
				delete(seenPIDs, pid)
			}
		}
		
		// Small delay to prevent high CPU usage
		time.Sleep(500 * time.Millisecond)
	}
}

// Custom DirEntry implementation for root directory (for Go <1.16 compatibility)
type fileInfoWrapper struct {
	name  string
	isDir bool
}

func (f *fileInfoWrapper) Name() string {
	return f.name
}

func (f *fileInfoWrapper) Size() int64 {
	return 0
}

func (f *fileInfoWrapper) Mode() os.FileMode {
	return 0
}

func (f *fileInfoWrapper) ModTime() time.Time {
	return time.Time{}
}

func (f *fileInfoWrapper) IsDir() bool {
	return f.isDir
}

func (f *fileInfoWrapper) Sys() interface{} {
	return nil
}

// monitorBashHistory tracks changes in bash history files
func (p *Program) monitorBashHistory(agentID string) {
	cache := newEventCache()

	// Track the last read position for each history file
	lastReadPositions := make(map[string]int64)

	homeDir := "/home"
	
	for {
		// Get a fresh list of directories each time
		dirs, err := ioutil.ReadDir(homeDir)
		if err != nil {
			fmt.Printf("Failed to read home directories: %v\n", err)
			time.Sleep(30 * time.Second)
			continue
		}

		// Add root's home directory
		dirs = append(dirs, &fileInfoWrapper{name: "root", isDir: true})

		for _, dir := range dirs {
			if !dir.IsDir() {
				continue
			}

			username := dir.Name()
			
			// Skip system users
			if strings.HasPrefix(username, "systemd-") || 
			   username == "nobody" || 
			   strings.HasPrefix(username, "_") {
				continue
			}
			
			var historyPath string

			if username == "root" {
				historyPath = "/root/.bash_history"
			} else {
				historyPath = filepath.Join(homeDir, username, ".bash_history")
			}

			// Check if the file exists and is readable
			fileInfo, err := os.Stat(historyPath)
			if err != nil {
				// File doesn't exist or can't be accessed
				continue
			}

			// Get the current file size
			currentSize := fileInfo.Size()

			// Get the last read position for this file
			lastPos, exists := lastReadPositions[historyPath]

			// If this is the first time we're reading this file,
			// or if the file hasn't changed, skip it
			if !exists {
				// First time seeing this file - just record its current size
				lastReadPositions[historyPath] = currentSize
				fmt.Printf("Tracking bash history for user %s (size: %d)\n", username, currentSize)
				continue
			}

			// If the file size hasn't increased, skip it
			if currentSize <= lastPos {
				continue
			}

			fmt.Printf("New bash history entries detected for user %s\n", username)

			// Open the file and seek to the last read position
			file, err := os.Open(historyPath)
			if err != nil {
				fmt.Printf("Failed to open bash history for user %s: %v\n", username, err)
				continue
			}

			// Seek to where we left off last time
			file.Seek(lastPos, 0)

			// Read only the new content
			newContent := make([]byte, currentSize-lastPos)
			_, err = file.Read(newContent)
			file.Close()

			if err != nil && err != io.EOF {
				fmt.Printf("Error reading bash history for user %s: %v\n", username, err)
				continue
			}

			// Update the last read position
			lastReadPositions[historyPath] = currentSize

			// Process each new line
			lines := strings.Split(string(newContent), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}

				// Create a unique key for this command
				cmdKey := fmt.Sprintf("%s_%s", username, line)
				if cache.shouldLog(cmdKey) {
					fmt.Printf("New bash history command for user %s: %s\n", username, line)
					
					activity := &TerminalActivity{
						Command:   line,
						User:      username,
						Timestamp: time.Now(),
					}

					log := Log{
						AgentID:        agentID,
						Timestamp:      time.Now().Format(time.RFC3339),
						Event:          "bash_history_command",
						Details:        fmt.Sprintf("New command executed: %s (user: %s)", line, username),
						Severity:       "low",
						AdditionalData: activity,
					}
					sendLog(log)
				}
			}
		}

		time.Sleep(5 * time.Second)
	}
}

// Keeping these functions for compatibility with original code
func processcommand(line string) *TerminalActivity {
	// This is now a legacy function, but keeping for compatibility
	fmt.Printf("Legacy processcommand called with: %s\n", line)
	return nil
}

func setupAuditRules() {
	// This is now a legacy function, but keeping for compatibility
	fmt.Println("Legacy setupAuditRules called, but not doing anything")
}

// detectTerminal starts monitoring terminal commands
func (p *Program) detecterminal(agentID string) {
	// Start the process monitoring (primary method)
	go p.monitorProcessEvents(agentID)
	fmt.Println("Process monitoring started")

	// Also monitor bash history files for changes (secondary method)
	go p.monitorBashHistory(agentID)
	fmt.Println("Bash history monitoring started")
}

func recordScreenAndUpload(agentID string, seconds int) string {
	tmpfile, err := ioutil.TempFile("", "recording-*.mp4")
	if err != nil {
		return fmt.Sprintf("Failed to create temp file: %v", err)
	}
	tmpPath := tmpfile.Name()
	tmpfile.Close()
	defer os.Remove(tmpPath)

	display := os.Getenv("DISPLAY")
	if display == "" {
		display = ":0.0"
	}

	cmd := exec.Command("ffmpeg", "-y", "-f", "x11grab", "-framerate", "15", "-t", strconv.Itoa(seconds), "-i", display, "-vcodec", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p", tmpPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Sprintf("Screen recording failed (requires ffmpeg + X11 DISPLAY %s): %v\n%s", display, err, string(out))
	}
	if err := sendFileToServer(agentID, tmpPath); err != nil {
		return fmt.Sprintf("Recorded %ds but upload failed: %v", seconds, err)
	}
	return fmt.Sprintf("Screen recording (%ds) uploaded to File Manager", seconds)
}

func listDirectoryJSON(dirPath string) string {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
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
			Name:  e.Name(),
			Path:  filepath.Join(dirPath, e.Name()),
			Size:  sz,
			IsDir: e.IsDir(),
			Mode:  mode,
		})
	}
	b, _ := json.Marshal(map[string]interface{}{"dir": dirPath, "entries": items})
	return string(b)
}

var (
	logBufMu        sync.Mutex
	logBuf          []Log
	screenStreamMu  sync.Mutex
	screenStreaming bool
	ptyMu           sync.Mutex
	ptyCmd          *exec.Cmd
	ptyStdin        io.WriteCloser
)

const maxBufferedLogs = 500

func isUSBAllowed(agentID, dev string) bool {
	resp, err := (&http.Client{Timeout: 4 * time.Second}).Get(ServerURL + "/usb-allowlist?agent_id=" + agentID)
	if err != nil {
		return true // fail-open if server unreachable
	}
	defer resp.Body.Close()
	var res struct {
		Data []struct {
			DeviceName string `json:"device_name"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return true
	}
	if len(res.Data) == 0 {
		return true // no allowlist configured yet -> allow
	}
	for _, item := range res.Data {
		if strings.Contains(strings.ToLower(dev), strings.ToLower(item.DeviceName)) {
			return true
		}
	}
	return false
}

func scanLANDevicesJSON() string {
	type lanDevice struct {
		IP        string `json:"ip"`
		MAC       string `json:"mac"`
		OpenPorts []int  `json:"open_ports"`
	}
	var devices []lanDevice
	seen := map[string]bool{}

	if data, err := os.ReadFile("/proc/net/arp"); err == nil {
		for i, line := range strings.Split(string(data), "\n") {
			if i == 0 {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 4 && fields[3] != "00:00:00:00:00:00" && !seen[fields[0]] {
				seen[fields[0]] = true
				var ports []int
				for _, p := range []int{22, 80, 443, 445, 3389, 8080} {
					if c, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", fields[0], p), 250*time.Millisecond); err == nil {
						ports = append(ports, p)
						c.Close()
					}
				}
				devices = append(devices, lanDevice{IP: fields[0], MAC: fields[3], OpenPorts: ports})
			}
		}
	}
	b, _ := json.Marshal(devices)
	return string(b)
}

func scanDirectoryForMalware(agentID, dir string) string {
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
		sha := strings.ToLower(computeFileSHA256(p))
		if name, hit := blocked[sha]; hit {
			qPath := p + ".isolated"
			if os.Rename(p, qPath) == nil {
				_ = os.Chmod(qPath, 0000)
				recordQuarantineOnServer(agentID, p, qPath, sha, fmt.Sprintf("%04o", info.Mode().Perm()))
				quarantined = append(quarantined, fmt.Sprintf("%s (%s)", p, name))
				sendLog(Log{
					AgentID:   agentID,
					Timestamp: time.Now().Format(time.RFC3339),
					Event:     "malware_detected",
					Details:   fmt.Sprintf("Quarantined %s matching blocklist %s (%s)", p, name, sha),
					Severity:  "critical",
				})
			}
		}
		return nil
	})
	return fmt.Sprintf("Scanned %d files in %s. Quarantined %d matches: %v", scanned, dir, len(quarantined), quarantined)
}

func startLinuxScreenStream(agentID string) {
	screenStreamMu.Lock()
	if screenStreaming {
		screenStreamMu.Unlock()
		return
	}
	screenStreaming = true
	screenStreamMu.Unlock()

	sentAny := false
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		screenStreamMu.Lock()
		active := screenStreaming
		screenStreamMu.Unlock()
		if !active {
			return
		}
		path, err := takeScreenshot(agentID)
		if err != nil {
			if !sentAny {
				sendOutput(Output{AgentID: agentID, Given_command: "screen-stream-start", Output: fmt.Sprintf("Screen capture error: %v", err)})
				break
			}
		} else {
			if b, readErr := os.ReadFile(path); readErr == nil {
				b64 := base64.StdEncoding.EncodeToString(b)
				sendJSONWithKey(fmt.Sprintf("%s/agents/%s/screen-frame", ServerURL, agentID), map[string]string{
					"image": b64,
				})
				sentAny = true
			}
			_ = os.Remove(path)
		}
		time.Sleep(700 * time.Millisecond)
	}
	screenStreamMu.Lock()
	screenStreaming = false
	screenStreamMu.Unlock()
}

func stopLinuxPTY() {
	ptyMu.Lock()
	defer ptyMu.Unlock()
	if ptyStdin != nil {
		_ = ptyStdin.Close()
		ptyStdin = nil
	}
	if ptyCmd != nil && ptyCmd.Process != nil {
		_ = ptyCmd.Process.Kill()
		ptyCmd = nil
	}
}

func startLinuxPTY(agentID string) string {
	stopLinuxPTY()
	ptyMu.Lock()
	defer ptyMu.Unlock()

	cmd := exec.Command("script", "-qfc", "/bin/bash", "/dev/null")
	if _, err := exec.LookPath("script"); err != nil {
		cmd = exec.Command("/bin/bash", "-i")
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Sprintf("Failed to open stdin: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Sprintf("Failed to open stdout: %v", err)
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return fmt.Sprintf("Failed to start shell: %v", err)
	}
	ptyCmd = cmd
	ptyStdin = stdin

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				sendJSONWithKey(fmt.Sprintf("%s/agents/%s/pty-output", ServerURL, agentID), map[string]string{
					"output": string(buf[:n]),
				})
			}
			if err != nil {
				break
			}
		}
		stopLinuxPTY()
	}()
	return "Interactive shell started"
}

func postJSONWithKey(targetURL string, payload interface{}) bool {
	data, err := json.Marshal(payload)
	if err != nil {
		return false
	}
	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewBuffer(data))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	if AgentKey != "" {
		req.Header.Set("X-Agent-Key", AgentKey)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func sendJSONWithKey(targetURL string, payload interface{}) {
	_ = postJSONWithKey(targetURL, payload)
}

func sendLog(logEntry Log) {
	if postJSONWithKey(backendURL, logEntry) {
		flushLogBuffer()
		return
	}
	logBufMu.Lock()
	if len(logBuf) >= maxBufferedLogs {
		logBuf = logBuf[1:] // drop oldest to stay bounded
	}
	logBuf = append(logBuf, logEntry)
	logBufMu.Unlock()
}

func flushLogBuffer() {
	logBufMu.Lock()
	if len(logBuf) == 0 {
		logBufMu.Unlock()
		return
	}
	pending := make([]Log, len(logBuf))
	copy(pending, logBuf)
	logBuf = nil
	logBufMu.Unlock()

	for i, entry := range pending {
		if !postJSONWithKey(backendURL, entry) {
			// Re-queue remaining unsent logs
			logBufMu.Lock()
			rem := pending[i:]
			if len(rem)+len(logBuf) > maxBufferedLogs {
				rem = rem[:maxBufferedLogs-len(logBuf)]
			}
			logBuf = append(rem, logBuf...)
			logBufMu.Unlock()
			return
		}
	}
}

func computeFileSHA256(path string) string {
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

func collectTelemetry(agentID string) map[string]interface{} {
	hostname, _ := os.Hostname()
	osVersion := runtime.GOOS
	arch := runtime.GOARCH
	if info, err := host.Info(); err == nil {
		osVersion = fmt.Sprintf("%s %s", info.Platform, info.PlatformVersion)
	}

	var cpuPct, memPct, diskPct float64
	var cpuModel string
	var totalRAM uint64
	if pcts, err := cpu.Percent(200*time.Millisecond, false); err == nil && len(pcts) > 0 {
		cpuPct = pcts[0]
	}
	if infos, err := cpu.Info(); err == nil && len(infos) > 0 {
		cpuModel = infos[0].ModelName
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		memPct = vm.UsedPercent
		totalRAM = vm.Total / (1024 * 1024)
	}
	if du, err := disk.Usage("/"); err == nil {
		diskPct = du.UsedPercent
	}

	serial := ""
	if b, err := os.ReadFile("/sys/class/dmi/id/product_serial"); err == nil {
		serial = strings.TrimSpace(string(b))
	} else if info, err := host.Info(); err == nil {
		serial = info.HostID
	}

	batteryPct := -1
	if b, err := os.ReadFile("/sys/class/power_supply/BAT0/capacity"); err == nil {
		if v, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
			batteryPct = v
		}
	}

	fwEnabled := false
	if out, err := exec.Command("ufw", "status").Output(); err == nil && strings.Contains(string(out), "Status: active") {
		fwEnabled = true
	} else if out, err := exec.Command("iptables", "-L", "-n").Output(); err == nil && strings.Count(string(out), "\n") > 8 {
		fwEnabled = true
	}

	diskEnc := false
	if out, err := exec.Command("lsblk", "-o", "TYPE").Output(); err == nil && strings.Contains(string(out), "crypt") {
		diskEnc = true
	}

	pendingUpdates := 0
	if out, err := exec.Command("bash", "-c", "apt list --upgradable 2>/dev/null | grep -c upgradable || true").Output(); err == nil {
		if v, err := strconv.Atoi(strings.TrimSpace(string(out))); err == nil {
			pendingUpdates = v
		}
	}

	ipAddr, macAddr := "", ""
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil || len(addrs) == 0 {
				continue
			}
			for _, a := range addrs {
				if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
					ipAddr = ipnet.IP.String()
					macAddr = iface.HardwareAddr.String()
					break
				}
			}
			if ipAddr != "" {
				break
			}
		}
	}

	return map[string]interface{}{
		"agent_id":         agentID,
		"hostname":         hostname,
		"os_version":       osVersion,
		"architecture":     arch,
		"ip_address":       ipAddr,
		"mac_address":      macAddr,
		"cpu_usage":        cpuPct,
		"mem_usage":        memPct,
		"disk_usage":       diskPct,
		"cpu_model":        cpuModel,
		"total_ram_mb":     totalRAM,
		"serial_number":    serial,
		"battery_pct":      batteryPct,
		"firewall_enabled": fwEnabled,
		"disk_encrypted":   diskEnc,
		"pending_updates":  pendingUpdates,
		"isolated":         isHostIsolated,
		"lost_mode":        isLostMode,
	}
}

func getLinuxSoftwareJSON() string {
	type pkgItem struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	var list []pkgItem
	out, err := exec.Command("dpkg-query", "-W", "-f=${Package}\t${Version}\n").Output()
	if err != nil {
		out, err = exec.Command("rpm", "-qa", "--qf", "%{NAME}\t%{VERSION}\n").Output()
	}
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			parts := strings.SplitN(line, "\t", 2)
			if len(parts) == 2 && parts[0] != "" {
				list = append(list, pkgItem{Name: parts[0], Version: parts[1]})
			}
		}
	}
	b, _ := json.Marshal(list)
	return string(b)
}

func getLinuxUsersJSON() string {
	type userItem struct {
		Username string `json:"username"`
		UID      string `json:"uid"`
		Shell    string `json:"shell"`
		IsAdmin  bool   `json:"is_admin"`
	}
	sudoMembers := map[string]bool{"root": true}
	if grpOut, err := exec.Command("getent", "group", "sudo").Output(); err == nil {
		parts := strings.Split(strings.TrimSpace(string(grpOut)), ":")
		if len(parts) >= 4 {
			for _, u := range strings.Split(parts[3], ",") {
				if u != "" {
					sudoMembers[u] = true
				}
			}
		}
	}
	var list []userItem
	if data, err := os.ReadFile("/etc/passwd"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Split(line, ":")
			if len(fields) < 7 {
				continue
			}
			uid, _ := strconv.Atoi(fields[2])
			if uid == 0 || (uid >= 1000 && uid < 65534) {
				list = append(list, userItem{
					Username: fields[0],
					UID:      fields[2],
					Shell:    fields[6],
					IsAdmin:  sudoMembers[fields[0]],
				})
			}
		}
	}
	b, _ := json.Marshal(list)
	return string(b)
}

func ensureLinuxDeps() {
	missing := false
	for _, bin := range []string{"scrot", "ffmpeg", "iptables", "curl"} {
		if _, err := exec.LookPath(bin); err != nil {
			missing = true
			break
		}
	}
	if !missing {
		return
	}
	cmd := `
if command -v apt-get >/dev/null 2>&1; then
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq || true
  apt-get install -y -qq libpcap0.8 curl ca-certificates iptables scrot ffmpeg fswebcam || apt-get install -y -qq libpcap0.8t64 curl ca-certificates iptables scrot ffmpeg fswebcam || true
elif command -v dnf >/dev/null 2>&1; then
  dnf install -y -q libpcap curl ca-certificates iptables scrot ffmpeg || true
elif command -v pacman >/dev/null 2>&1; then
  pacman -Sy --noconfirm --needed libpcap curl ca-certificates iptables scrot ffmpeg || true
elif command -v apk >/dev/null 2>&1; then
  apk add --no-cache libpcap curl ca-certificates iptables ffmpeg scrot || true
fi`
	_ = exec.Command("bash", "-c", cmd).Run()
}

func selfUpdateLinuxAgent(agentID string) string {
	ensureLinuxDeps()
	dlURL := fmt.Sprintf("%s/agents/%s/download?rebuild=1", ServerURL, agentID)
	tmpPath := "/tmp/silo-agent-update"
	resp, err := http.Get(dlURL)
	if err != nil {
		return fmt.Sprintf("Self-update download failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("Self-update server returned %s", resp.Status)
	}
	out, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Sprintf("Failed to create temp binary: %v", err)
	}
	_, copyErr := io.Copy(out, resp.Body)
	out.Close()
	if copyErr != nil {
		return fmt.Sprintf("Failed to write binary: %v", copyErr)
	}
	_ = os.Chmod(tmpPath, 0755)
	exePath, err := os.Executable()
	if err != nil {
		exePath = "/usr/local/bin/silo-agent"
	}
	if err := os.Rename(tmpPath, exePath); err != nil {
		return fmt.Sprintf("Failed to replace binary: %v", err)
	}
	go func() {
		time.Sleep(1 * time.Second)
		exec.Command("systemctl", "restart", "silo-edr").Run()
	}()
	return "Agent updated and restarting service..."
}

func getProcessListJSON() string {
	type procInfo struct {
		PID     int32   `json:"pid"`
		PPID    int32   `json:"ppid"`
		Name    string  `json:"name"`
		User    string  `json:"user"`
		CPU     float64 `json:"cpu"`
		Mem     float32 `json:"mem"`
		Cmdline string  `json:"cmdline"`
	}
	var list []procInfo
	procs, err := process.Processes()
	if err != nil {
		return "[]"
	}
	for _, p := range procs {
		name, _ := p.Name()
		ppid, _ := p.Ppid()
		usr, _ := p.Username()
		cpuP, _ := p.CPUPercent()
		memP, _ := p.MemoryPercent()
		cmd, _ := p.Cmdline()
		list = append(list, procInfo{
			PID: p.Pid, PPID: ppid, Name: name, User: usr,
			CPU: cpuP, Mem: memP, Cmdline: cmd,
		})
	}
	b, _ := json.Marshal(list)
	return string(b)
}

func getLinuxServicesJSON() string {
	type svcItem struct {
		Name   string `json:"name"`
		Status string `json:"status"`
		Desc   string `json:"description"`
	}
	out, err := exec.Command("systemctl", "list-units", "--type=service", "--all", "--no-pager", "--no-legend", "--plain").Output()
	if err != nil {
		return "[]"
	}
	var list []svcItem
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		desc := strings.Join(fields[4:], " ")
		list = append(list, svcItem{
			Name:   fields[0],
			Status: fields[3],
			Desc:   desc,
		})
	}
	b, _ := json.Marshal(list)
	return string(b)
}

func getSocketsJSON() string {
	conns, err := gopsutilnet.Connections("inet")
	if err != nil {
		return "[]"
	}
	b, _ := json.Marshal(conns)
	return string(b)
}

func isolateHostNetwork() string {
	u, err := url.Parse(ServerURL)
	if err != nil {
		return fmt.Sprintf("Failed to parse ServerURL: %v", err)
	}
	c2Host := u.Hostname()
	if ips, err := net.LookupIP(c2Host); err == nil && len(ips) > 0 {
		c2Host = ips[0].String()
	}

	exec.Command("iptables", "-N", "SILO_ISOLATE").Run()
	cmds := [][]string{
		{"iptables", "-F", "SILO_ISOLATE"},
		{"iptables", "-A", "SILO_ISOLATE", "-i", "lo", "-j", "ACCEPT"},
		{"iptables", "-A", "SILO_ISOLATE", "-o", "lo", "-j", "ACCEPT"},
		{"iptables", "-A", "SILO_ISOLATE", "-s", c2Host, "-j", "ACCEPT"},
		{"iptables", "-A", "SILO_ISOLATE", "-d", c2Host, "-j", "ACCEPT"},
		{"iptables", "-A", "SILO_ISOLATE", "-j", "DROP"},
		{"iptables", "-I", "INPUT", "1", "-j", "SILO_ISOLATE"},
		{"iptables", "-I", "OUTPUT", "1", "-j", "SILO_ISOLATE"},
	}
	for _, args := range cmds {
		if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
			return fmt.Sprintf("Host isolation failed (requires root + iptables): %v %s", err, string(out))
		}
	}
	isHostIsolated = true
	return fmt.Sprintf("Host network isolated via iptables (only C2 %s allowed)", c2Host)
}

func unisolateHostNetwork() string {
	exec.Command("iptables", "-D", "INPUT", "-j", "SILO_ISOLATE").Run()
	exec.Command("iptables", "-D", "OUTPUT", "-j", "SILO_ISOLATE").Run()
	exec.Command("iptables", "-F", "SILO_ISOLATE").Run()
	exec.Command("iptables", "-X", "SILO_ISOLATE").Run()
	isHostIsolated = false
	return "Host network isolation lifted"
}

func fetchFileFromServer(fileURL, destPath string) string {
	resp, err := http.Get(fileURL)
	if err != nil {
		return fmt.Sprintf("Failed to download %s: %v", fileURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("Server returned %s", resp.Status)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Sprintf("Failed to create %s: %v", destPath, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Sprintf("Failed to write %s: %v", destPath, err)
	}
	os.Chmod(destPath, 0755)
	return fmt.Sprintf("Deployed %s to %s", fileURL, destPath)
}

func recordQuarantineOnServer(agentID, origPath, qPath, sha, mode string) {
	sendJSONWithKey(quarantineURL, map[string]string{
		"agent_id":        agentID,
		"original_path":   origPath,
		"quarantine_path": qPath,
		"sha256":          sha,
		"original_mode":   mode,
		"status":          "quarantined",
	})
}


//Helper function
func sendOutput(out Output) {
	out.Status = "completed"
	sendJSONWithKey(OutputURL, out)
}

// Function to send a single file to the server
func sendFileToServer(agentID, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add agent ID field
	err = writer.WriteField("agent_id", agentID)
	if err != nil {
		return fmt.Errorf("failed to write agent ID field: %v", err)
	}

	// Add file field
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return fmt.Errorf("failed to create form file: %v", err)
	}

	// Copy file content to form
	_, err = io.Copy(part, file)
	if err != nil {
		return fmt.Errorf("failed to copy file content: %v", err)
	}

	// Close writer
	err = writer.Close()
	if err != nil {
		return fmt.Errorf("failed to close writer: %v", err)
	}

	// Create request
	req, err := http.NewRequest("POST", uploadURL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned non-OK status: %s", resp.Status)
	}

	return nil
}

func main() {
	svcConfig := &service.Config{
		Name:        "Silo",
		DisplayName: "Silo",
		Description: "Comprehensive system security monitoring agent",
	}

	prg := &Program{}
	s, err := service.New(prg, svcConfig)
	if err != nil {
		fmt.Printf("Failed to initialize service: %v\n", err)
		return
	}

	
	api := flag.String("api", ServerURL, "Api Url")
	mode := flag.String("mode", "service", "Mode to run the agent: service or normal")
	flag.Parse()
	backendURL = *api + "/logs"
	uploadURL = *api + "/upload"
	OutputURL = *api + "/output"
	commandURL = *api + "/command"
	quarantineURL = *api + "/quarantine"
	eventsCmdURL = *api + "/events/commands"
    





	if *mode == "normal" {
		prg.run()
		return
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			err = s.Install()
			if err != nil {
				fmt.Printf("Failed to install service: %v\n", err)
			}
			return
		case "uninstall":
			err = s.Uninstall()
			if err != nil {
				fmt.Printf("Failed to uninstall service: %v\n", err)
			}
			return
		case "start":
			err = s.Start()

			if err != nil {
				fmt.Printf("Failed to start service: %v\n", err)
			}
			return
		case "stop":
			err = s.Stop()
			if err != nil {
				fmt.Printf("Failed to stop service: %v\n", err)
			}
			return
		}
	}

	err = s.Run()
	if err != nil {
		fmt.Printf("Service failed: %v\n", err)
	}
}
