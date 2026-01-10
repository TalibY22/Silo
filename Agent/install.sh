

set -e



if [ "$EUID" -ne 0 ]; then 
    echo "Error: This script must be run as root (use sudo)"
    exit 1
fi

# Get thhe user who called
ACTUAL_USER="${SUDO_USER:-$USER}"
ACTUAL_HOME=$(eval echo ~$ACTUAL_USER)

echo "[1/7] Checking system requirements..."


if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.16 or later."
    echo "Visit: https://golang.org/doc/install"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✓ Go version $GO_VERSION found"

echo ""
echo "[2/7] Installing system dependencies..."

# Detect package manager
if command -v apt-get &> /dev/null; then
    apt-get update
    apt-get install -y libpcap-dev gcc make imagemagick scrot
elif command -v yum &> /dev/null; then
    yum install -y libpcap-devel gcc make ImageMagick scrot
elif command -v dnf &> /dev/null; then
    dnf install -y libpcap-devel gcc make ImageMagick scrot
else
    echo "Warning: Could not detect package manager. Please install libpcap-dev manually."
fi


echo ""
echo "[3/7] Setting up project directory..."


WORK_DIR="/tmp/edrSilo"
rm -rf $WORK_DIR
mkdir -p $WORK_DIR
cd $WORK_DIR

# Copy the Go source file
if [ -f "$ACTUAL_HOME/LinuxAgent.go" ]; then
    cp "$ACTUAL_HOME/LinuxAgent.go" .
elif [ -f "./LinuxAgent.go" ]; then
    echo "Using LinuxAgent.go from current directory"
else
    echo "Error: main.go not found. Please ensure main.go is in the current directory."
    exit 1
fi

echo "Source files ready"

echo ""
echo "[4/7] Installing Go dependencies..."

# Initialize Go module
sudo -u $ACTUAL_USER go mod init edr-agent 2>/dev/null || true

# Install dependencies
sudo -u $ACTUAL_USER go get github.com/fsnotify/fsnotify
sudo -u $ACTUAL_USER go get github.com/google/gopacket
sudo -u $ACTUAL_USER go get github.com/google/gopacket/pcap
sudo -u $ACTUAL_USER go get github.com/kardianos/service
sudo -u $ACTUAL_USER go get github.com/shirou/gopsutil/process

echo "Go dependencies installed"

echo ""
echo "[5/7] Building EDR agent..."

# Build the agent
sudo -u $ACTUAL_USER go build -o edr-agent LinuxAgent.go

# Set capabilities for network monitoring
chmod +x edr-agent
cp edr-agent /usr/local/bin/
#setcap cap_net_raw,cap_net_admin=eip /usr/local/bin/edr-agent

echo "Agent nt built and installed to /usr/local/bin/edr-agent"

echo ""
echo "[6/7] Installing as systemd service..."

# Install the service
/usr/local/bin/edr-agent install

# Reload systemd
systemctl daemon-reload

# Enable the service
systemctl enable Silo.service

echo "✓ Service installed and enabled"

echo ""
echo "[7/7] Starting the service..."

# Start the service
systemctl start Silo.service

# Wait a moment for service to start
sleep 2

# Check status
if systemctl is-active --quiet Silo.service; then
    echo "✓ Service started successfully"
else
    echo "⚠ Service may have failed to start. Check status below:"
    systemctl status Silo.service
fi

echo ""
echo "================================================"
echo "Installation Complete!"
echo "================================================"
echo ""
echo "Service name: Silo"
echo "Binary location: /usr/local/bin/edr-agent"
echo ""
echo "Useful commands:"
echo "  Check status:  sudo systemctl status Silo.service"
echo "  View logs:     sudo journalctl -u Silo.service -f"
echo "  Stop service:  sudo systemctl stop Silo.service"
echo "  Start service: sudo systemctl start Silo.service"
echo "  Restart:       sudo systemctl restart Silo.service"
echo "  Uninstall:     sudo /usr/local/bin/edr-agent uninstall"
echo ""
echo "⚠ Important: Make sure your backend server is running at:"
echo "   http://localhost:8080"
echo ""