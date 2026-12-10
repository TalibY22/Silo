# Silo

I built Silo so I wouldn't have to SSH into my home servers and Windows PCs one by one just to check what's running, pull a file, or reboot something. It's a lightweight EDR and device manager written in Go and Vue.

Only run this on machines you own or have permission to manage.

## How it actually works

None of your computers need open ports. Every machine runs a small background service that dials out to the Silo server, which means it works behind home routers and NAT without port forwarding.

```mermaid
flowchart LR
    You[Browser] --> Nginx[Nginx :80]
    Nginx --> Server[Go Server :8080]
    Linux[Linux Agent] -->|Heartbeats, logs, files| Server
    Win[Windows Agent] -->|Heartbeats, logs, files| Server
    Server -->|Commands over SSE| Linux
    Server -->|Commands over SSE| Win
```

When you add a computer in the UI, the server compiles a binary with your server URL, agent ID, and API key baked into it. You run a single `curl` or PowerShell command on that machine, and it installs itself as a service.

Once connected, the agent keeps an open SSE stream to the server. Clicking a button in the UI (like taking a screenshot, killing a process, browsing files, or opening an interactive shell) pushes the command down immediately and streams the result back to your browser.

On the security side, agents watch for new processes, file changes (with SHA-256 hashes), persistence edits (`systemd`, `cron`, `authorized_keys`), DNS lookups, and USB drives. Anything matching a detection rule creates an alert, can ping a Slack/Discord webhook, and can trigger an automatic response like isolating the host.

## Running it with Docker

Docker is the easiest way to run Silo locally or on a VPS.

1. Copy the example env file and edit it:

```bash
cp .env.example .env
```

Set `SILO_PUBLIC_URL` to the IP or domain your other computers can reach (or leave `http://localhost:8080` if you're only testing on one machine), and change the default password and JWT secret:

```env
SILO_PUBLIC_URL=http://192.168.100.13:8080
SILO_CORS_ORIGINS=http://localhost,http://192.168.100.13
SILO_ADMIN_USER=admin
SILO_ADMIN_PASS=change-this-password
SILO_JWT_SECRET=change-this-random-secret
```

2. Build and start everything:

```bash
docker compose up -d --build
```

3. Open `http://localhost/` (or `http://<your-ip>/`) and log in with the username and password from `.env`.

## Adding a computer

Go to **Agents -> Add Agent**, pick a name, group tag (optional), and OS (`Linux` or `Windows`). After saving, copy the command it gives you and run it on that computer:

Linux:
```bash
curl -sSL http://<your-ip>:8080/agents/<id>/install | sudo bash
```

Windows (PowerShell):
```powershell
irm http://<your-ip>:8080/agents/<id>/install.ps1 | iex
```

On Linux, the script installs `libpcap`, `iptables`, `scrot`, and `ffmpeg` if needed, downloads the binary, and sets up a `silo-edr` systemd service. On Windows, the binary has no external dependencies and registers itself as the `SiloEDR` service.

## What's in the UI

- **Dashboard** - Online/offline counts, open alerts, and a 24-hour event chart.
- **Agents** - Fleet list with CPU/RAM, group tags, Wake-on-LAN for offline machines, and group commands. Clicking any machine opens its detail view with:
  - Remote shell + a live interactive PTY tab (`bash` / `cmd.exe`)
  - Live screen view (streams frames from Linux X11 or Windows desktops)
  - Processes (`kill` / `suspend`), Services (`start` / `stop` / `restart`), and open sockets
  - Installed software list, package installer, and OS updates
  - Local user list (with disable account) and LAN scanner to spot unmanaged devices on your Wi-Fi
  - Quick containment: isolate host (firewall lockdown keeping only Silo reachable), lost mode, agent self-update, and guarded remote wipe
- **File Manager** - Browse directories on any online machine, pull files, take screenshots or screen recordings, and run a quick static check (SHA-256, MD5, entropy, suspicious strings, VirusTotal link).
- **Alerts & Rules** - Triage alerts and add custom detection rules.
- **Automation** - Scheduled jobs, auto-response playbooks, SHA-256 malware blocklist, and USB allowlist.
- **Users & Audit** - Manage `admin`, `operator`, and `readonly` accounts and see who ran what.

## Screenshots

### Dashboard
![Dashboard](docs/screenshots/dashboard.png)

### Agents
![Agents](docs/screenshots/agents.png)

### File Manager
![File Manager](docs/screenshots/files.png)

### Alerts & Rules
![Alerts & Rules](docs/screenshots/alerts.png)

### Automation & Policies
![Automation & Policies](docs/screenshots/automation.png)

### Terminal
![Terminal](docs/screenshots/terminal.png)

### Users & Audit
![Users & Audit](docs/screenshots/admin.png)

## License

MIT
