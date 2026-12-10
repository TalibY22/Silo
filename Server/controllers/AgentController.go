package controllers

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"edr/Server/middleware"
	"edr/Server/models"
	"edr/Server/realtime"

	"github.com/gin-gonic/gin"
)

// ShowAgents retrieves all agents from the database and computes live online/offline status.
func ShowAgents(c *gin.Context) {
	var agents []models.Agent
	models.DB.Find(&agents)

	now := time.Now()
	for i := range agents {
		if agents[i].LastSeen.IsZero() || now.Sub(agents[i].LastSeen) > 90*time.Second {
			agents[i].Status = "offline"
		} else {
			agents[i].Status = "online"
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": agents})
}

// GetAgent retrieves a single agent by ID with live online/offline status.
func GetAgent(c *gin.Context) {
	id := c.Param("id")
	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}
	if agent.LastSeen.IsZero() || time.Since(agent.LastSeen) > 90*time.Second {
		agent.Status = "offline"
	} else {
		agent.Status = "online"
	}
	c.JSON(http.StatusOK, gin.H{"data": agent})
}

func resolveServerURL(explicit string, c *gin.Context) string {
	if s := strings.TrimRight(explicit, "/"); s != "" {
		return s
	}
	if envURL := strings.TrimRight(os.Getenv("SILO_PUBLIC_URL"), "/"); envURL != "" {
		return envURL
	}
	return "http://" + c.Request.Host
}

// StoreAgents creates a new agent in the database and compiles its binary with an embedded API key.
func StoreAgents(c *gin.Context) {
	var input models.CreateAgent
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	serverURL := resolveServerURL(input.ServerURL, c)

	groupTag := strings.TrimSpace(input.GroupTag)
	if groupTag == "" {
		groupTag = "default"
	}

	apiKey := middleware.GenerateAPIKey()
	agent := models.Agent{
		Name:        input.Name,
		GroupTag:    groupTag,
		OS:          input.OS,
		Status:      input.Status,
		IpAddress:   input.IpAddress,
		MacAddress:  input.MacAddress,
		ServerURL:   serverURL,
		Description: input.Description,
		ApiKey:      apiKey,
		LastSeen:    time.Now(),
	}

	if err := models.DB.Create(&agent).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := compileAgentBinary(agent, serverURL); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"data":    agent,
			"api_key": apiKey,
			"warning": "Agent created but binary compilation failed: " + err.Error(),
		})
		return
	}

	middleware.RecordAudit(c, "create_agent", agent.Name, fmt.Sprintf("OS=%s Group=%s", agent.OS, agent.GroupTag))
	c.JSON(http.StatusOK, gin.H{"data": agent, "api_key": apiKey})
}

func UpdateAgent(c *gin.Context) {
	id := c.Param("id")
	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	var input struct {
		Name        string `json:"name"`
		GroupTag    string `json:"group_tag"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.Name != "" {
		agent.Name = input.Name
	}
	if input.GroupTag != "" {
		agent.GroupTag = input.GroupTag
	}
	agent.Description = input.Description
	models.DB.Save(&agent)
	c.JSON(http.StatusOK, gin.H{"data": agent})
}

// HealthCheck handles both GET ?agent_id=... and POST JSON AgentHeartbeat telemetry.
func HealthCheck(c *gin.Context) {
	agentID := c.Query("agent_id")
	var hb models.AgentHeartbeat

	if c.Request.Method == http.MethodPost {
		if err := c.ShouldBindJSON(&hb); err == nil && hb.AgentID != "" && agentID == "" {
			agentID = hb.AgentID
		}
	}

	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Agent ID required"})
		return
	}

	var agent models.Agent
	if err := models.DB.Where("id = ?", agentID).First(&agent).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	agent.LastSeen = time.Now()
	agent.Status = "online"
	if hb.Hostname != "" {
		agent.Hostname = hb.Hostname
	}
	if hb.OSVersion != "" {
		agent.OSVersion = hb.OSVersion
	}
	if hb.Architecture != "" {
		agent.Architecture = hb.Architecture
	}
	if hb.IpAddress != "" {
		agent.IpAddress = hb.IpAddress
	}
	if hb.MacAddress != "" {
		agent.MacAddress = hb.MacAddress
	}
	if c.Request.Method == http.MethodPost {
		agent.CpuUsage = hb.CpuUsage
		agent.MemUsage = hb.MemUsage
		agent.DiskUsage = hb.DiskUsage
		agent.Isolated = hb.Isolated
		agent.LostMode = hb.LostMode
		if hb.CpuModel != "" {
			agent.CpuModel = hb.CpuModel
		}
		if hb.TotalRAMMB > 0 {
			agent.TotalRAMMB = hb.TotalRAMMB
		}
		if hb.SerialNumber != "" {
			agent.SerialNumber = hb.SerialNumber
		}
		if hb.BatteryPct >= 0 {
			agent.BatteryPct = hb.BatteryPct
		}
		if hb.FirewallEnabled != nil {
			agent.FirewallEnabled = *hb.FirewallEnabled
		}
		if hb.DiskEncrypted != nil {
			agent.DiskEncrypted = *hb.DiskEncrypted
		}
		if hb.PendingUpdates != nil {
			agent.PendingUpdates = *hb.PendingUpdates
		}
		if hb.FirewallEnabled != nil || hb.DiskEncrypted != nil {
			if agent.FirewallEnabled && agent.DiskEncrypted {
				agent.ComplianceStatus = "compliant"
			} else {
				agent.ComplianceStatus = "non_compliant"
			}
		}
	}

	models.DB.Save(&agent)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// DeleteAgent deletes an agent and its compiled binary.
func DeleteAgent(c *gin.Context) {
	id := c.Param("id")

	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	if err := models.DB.Delete(&agent).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Clean up associated records so a reused ID never inherits old telemetry/logs
	models.DB.Where("agent_id = ?", id).Delete(&models.Command{})
	models.DB.Where("agent_id = ?", id).Delete(&models.Output{})
	models.DB.Where("agent_id = ?", id).Delete(&models.Log{})
	models.DB.Where("agent_id = ?", id).Delete(&models.Alert{})
	models.DB.Where("agent_id = ?", id).Delete(&models.QuarantineItem{})

	var agentFiles []models.Files
	models.DB.Where("agent = ?", id).Find(&agentFiles)
	for _, f := range agentFiles {
		_ = os.Remove(filepath.Join("./Server/Uploads", f.Filename))
	}
	models.DB.Where("agent = ?", id).Delete(&models.Files{})

	_ = os.Remove(filepath.Join("./Server/Binaries", "edr-agent-"+id))
	_ = os.Remove(filepath.Join("./Server/Binaries", "edr-agent-"+id+".exe"))

	middleware.RecordAudit(c, "delete_agent", agent.Name, "Agent ID "+id)
	c.JSON(http.StatusOK, gin.H{"data": true})
}

// WakeAgent sends a Wake-on-LAN magic packet (UDP :9) to the agent's stored MAC address.
func WakeAgent(c *gin.Context) {
	id := c.Param("id")
	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}
	if agent.MacAddress == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No MAC address recorded for this agent yet"})
		return
	}

	hwAddr, err := net.ParseMAC(agent.MacAddress)
	if err != nil || len(hwAddr) != 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid MAC address: " + agent.MacAddress})
		return
	}

	var packet [102]byte
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	for i := 1; i <= 16; i++ {
		copy(packet[i*6:], hwAddr)
	}

	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{IP: net.IPv4bcast, Port: 9})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open UDP socket: " + err.Error()})
		return
	}
	defer conn.Close()
	if _, err := conn.Write(packet[:]); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send WoL packet: " + err.Error()})
		return
	}

	middleware.RecordAudit(c, "wake_agent", agent.Name, "MAC "+agent.MacAddress)
	c.JSON(http.StatusOK, gin.H{"message": "Wake-on-LAN magic packet sent to " + agent.MacAddress})
}

// ReceiveScreenFrame relays a live JPEG/PNG screen frame from an agent to the UI via SSE.
func ReceiveScreenFrame(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Image string `json:"image" binding:"required"` // base64 JPEG/PNG
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	realtime.GlobalHub.PublishEvent("screen_frame", map[string]string{
		"agent_id": id,
		"image":    req.Image,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ReceivePTYOutput relays interactive shell stdout/stderr chunks from an agent to the UI via SSE.
func ReceivePTYOutput(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Output string `json:"output"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	realtime.GlobalHub.PublishEvent("pty_output", map[string]string{
		"agent_id": id,
		"output":   req.Output,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// DownloadAgent serves the compiled agent binary, compiling on-demand if missing.
func DownloadAgent(c *gin.Context) {
	id := c.Param("id")
	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	serverURL := agent.ServerURL
	if serverURL == "" {
		serverURL = resolveServerURL(c.Query("server_url"), c)
	} else if q := strings.TrimRight(c.Query("server_url"), "/"); q != "" {
		serverURL = q
	}

	binaryName := "edr-agent-" + id
	if agent.OS == "windows" {
		binaryName += ".exe"
	}
	binaryPath := filepath.Join("./Server/Binaries", binaryName)

	_, statErr := os.Stat(binaryPath)
	if os.IsNotExist(statErr) || c.Query("rebuild") == "1" {
		if err := compileAgentBinary(agent, serverURL); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compile agent binary: " + err.Error()})
			return
		}
	}

	c.FileAttachment(binaryPath, binaryName)
}

// InstallScriptLinux returns a bash one-liner script to download, install, and start the agent.
func InstallScriptLinux(c *gin.Context) {
	id := c.Param("id")
	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.String(http.StatusNotFound, "echo 'Agent not found'\nexit 1\n")
		return
	}

	serverURL := agent.ServerURL
	if serverURL == "" {
		serverURL = resolveServerURL(c.Query("server_url"), c)
	} else if q := strings.TrimRight(c.Query("server_url"), "/"); q != "" {
		serverURL = q
	}

	script := fmt.Sprintf(`#!/usr/bin/env bash
set -e
echo "[SILO EDR] Checking dependencies for Agent #%d (%s)..."

install_deps() {
  if command -v apt-get >/dev/null 2>&1; then
    export DEBIAN_FRONTEND=noninteractive
    if ! (ldconfig -p 2>/dev/null | grep -q libpcap); then
      apt-get update -qq || true
      apt-get install -y -qq libpcap0.8 curl ca-certificates iptables || apt-get install -y -qq libpcap0.8t64 curl ca-certificates iptables || true
    fi
    apt-get install -y -qq scrot ffmpeg fswebcam || true
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y -q libpcap curl ca-certificates iptables || true
    dnf install -y -q scrot ffmpeg fswebcam || true
  elif command -v yum >/dev/null 2>&1; then
    yum install -y -q libpcap curl ca-certificates iptables || true
  elif command -v pacman >/dev/null 2>&1; then
    pacman -Sy --noconfirm --needed libpcap curl ca-certificates iptables scrot ffmpeg fswebcam || true
  elif command -v apk >/dev/null 2>&1; then
    apk add --no-cache libpcap curl ca-certificates iptables ffmpeg scrot || true
  fi
}

install_deps || true

echo "[SILO EDR] Downloading Agent #%d (%s)..."
BIN_PATH="/usr/local/bin/silo-agent"
curl -fsSL "%s/agents/%d/download" -o "$BIN_PATH"
chmod +x "$BIN_PATH"

if command -v systemctl >/dev/null 2>&1; then
  cat >/etc/systemd/system/silo-edr.service <<EOF
[Unit]
Description=Silo EDR Agent
After=network.target

[Service]
ExecStart=$BIN_PATH -api %s -mode normal
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable --now silo-edr
  echo "[SILO EDR] Service 'silo-edr' started and enabled!"
else
  nohup "$BIN_PATH" -api "%s" -mode normal >/var/log/silo-agent.log 2>&1 &
  echo "[SILO EDR] Agent started in background (PID $!)!"
fi
`, agent.ID, agent.Name, agent.ID, agent.Name, serverURL, agent.ID, serverURL, serverURL)

	c.Data(http.StatusOK, "text/x-shellscript; charset=utf-8", []byte(script))
}

// InstallScriptWindows returns a PowerShell one-liner script to download, install, and start the agent.
func InstallScriptWindows(c *gin.Context) {
	id := c.Param("id")
	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.String(http.StatusNotFound, "Write-Error 'Agent not found'; exit 1\n")
		return
	}

	serverURL := agent.ServerURL
	if serverURL == "" {
		serverURL = resolveServerURL(c.Query("server_url"), c)
	} else if q := strings.TrimRight(c.Query("server_url"), "/"); q != "" {
		serverURL = q
	}

	script := fmt.Sprintf(`$ErrorActionPreference = "Stop"
Write-Host "[SILO EDR] Installing Windows Agent #%d (%s)..." -ForegroundColor Cyan
$dir = "C:\ProgramData\SiloEDR"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$exe = Join-Path $dir "silo-agent.exe"
Invoke-WebRequest -Uri "%s/agents/%d/download" -OutFile $exe

$svcName = "SiloEDR"
$existing = Get-Service -Name $svcName -ErrorAction SilentlyContinue
if ($existing) {
    Stop-Service -Name $svcName -Force -ErrorAction SilentlyContinue
    sc.exe delete $svcName | Out-Null
    Start-Sleep -Seconds 1
}

try {
    New-Service -Name $svcName -BinaryPathName "$exe -api %s -mode service" -DisplayName "Silo EDR Agent" -StartupType Automatic | Out-Null
    Start-Service -Name $svcName
    Write-Host "[SILO EDR] Windows Service '$svcName' installed and running!" -ForegroundColor Green
} catch {
    Write-Host "[SILO EDR] Starting agent in background (non-admin fallback)..." -ForegroundColor Yellow
    Start-Process -FilePath $exe -ArgumentList "-api %s -mode normal" -WindowStyle Hidden
    Write-Host "[SILO EDR] Agent started!" -ForegroundColor Green
}
`, agent.ID, agent.Name, serverURL, agent.ID, serverURL, serverURL)

	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(script))
}

// compileAgentBinary builds the agent binary with embedded ServerURL, AgentID, and AgentKey.
func compileAgentBinary(agent models.Agent, serverURL string) error {
	binariesDir := "./Server/Binaries"
	if err := os.MkdirAll(binariesDir, os.ModePerm); err != nil {
		return err
	}

	outputFile := filepath.Join(binariesDir, "edr-agent-"+strconv.Itoa(int(agent.ID)))
	ldflags := fmt.Sprintf("-X main.ServerURL=%s -X main.AgentID=%d -X main.AgentKey=%s", serverURL, agent.ID, agent.ApiKey)

	var cmd *exec.Cmd
	switch agent.OS {
	case "linux":
		cmd = exec.Command("go", "build", "-ldflags", ldflags, "-o", outputFile, "./Agent/LinuxAgent.go")
	case "windows":
		cmd = exec.Command("go", "build", "-ldflags", ldflags, "-o", outputFile+".exe", "./Agent/WindowsAgent.go")
	case "macos":
		cmd = exec.Command("go", "build", "-ldflags", ldflags, "-o", outputFile, "./Agent/LinuxAgent.go")
	default:
		return nil
	}

	env := os.Environ()
	if agent.OS == "windows" {
		env = append(env, "GOOS=windows")
	} else if agent.OS == "macos" {
		env = append(env, "GOOS=darwin")
	}
	cmd.Env = env

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, string(output))
	}
	return nil
}
