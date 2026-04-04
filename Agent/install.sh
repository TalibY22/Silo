#!/bin/bash
set -e

if [ "$EUID" -ne 0 ]; then 
    echo "Requires root."
    exit 1
fi

ACTUAL_USER="${SUDO_USER:-$USER}"
ACTUAL_HOME=$(eval echo ~$ACTUAL_USER)

if ! command -v go &> /dev/null; then
    echo "Go required."
    exit 1
fi

if command -v apt-get &> /dev/null; then
    apt-get update -qq && apt-get install -yq libpcap-dev gcc make imagemagick scrot fswebcam > /dev/null 2>&1
elif command -v yum &> /dev/null; then
    yum install -yq libpcap-devel gcc make ImageMagick scrot fswebcam > /dev/null 2>&1
elif command -v dnf &> /dev/null; then
    dnf install -yq libpcap-devel gcc make ImageMagick scrot fswebcam > /dev/null 2>&1
fi

WORK_DIR="/tmp/edrSilo"
rm -rf $WORK_DIR
mkdir -p $WORK_DIR
cd $WORK_DIR

if [ -f "$ACTUAL_HOME/LinuxAgent.go" ]; then
    cp "$ACTUAL_HOME/LinuxAgent.go" .
elif [ -f "./LinuxAgent.go" ]; then
    echo ""
else
    echo "LinuxAgent.go not found."
    exit 1
fi

sudo -u $ACTUAL_USER go mod init edr-agent > /dev/null 2>&1 || true
sudo -u $ACTUAL_USER go get github.com/fsnotify/fsnotify > /dev/null 2>&1
sudo -u $ACTUAL_USER go get github.com/google/gopacket > /dev/null 2>&1
sudo -u $ACTUAL_USER go get github.com/google/gopacket/pcap > /dev/null 2>&1
sudo -u $ACTUAL_USER go get github.com/kardianos/service > /dev/null 2>&1
sudo -u $ACTUAL_USER go get github.com/shirou/gopsutil/process > /dev/null 2>&1

sudo -u $ACTUAL_USER go build -o edr-agent LinuxAgent.go
chmod +x edr-agent
cp edr-agent /usr/local/bin/

/usr/local/bin/edr-agent install > /dev/null 2>&1 || true
systemctl daemon-reload > /dev/null 2>&1
systemctl enable Silo.service > /dev/null 2>&1
systemctl start Silo.service > /dev/null 2>&1

echo "Done."