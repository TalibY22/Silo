# Silo EDR

## Overview

**Silo EDR** is a lightweight Endpoint Detection & Response platform built with **Go** and **Vue 3**, supporting **Linux** and **Windows** endpoints. It combines real-time host telemetry, rule-based threat detection mapped to MITRE ATT&CK, and active incident response (host network isolation, process termination/suspension, reversible file quarantine, file deployment, and remote shell).

> **Disclaimer:** Intended for educational purposes, controlled lab environments, and authorized security testing. Do not deploy on systems without explicit authorization.

---

## Features

* **Detection & Alerting:** Server-side detection engine with customizable rules and MITRE ATT&CK tags (`open`, `investigating`, `resolved`, `false_positive` triage workflow).
* **Endpoint Telemetry:** Live CPU, RAM, disk, IP/MAC, OS version, and real-time event streaming over Server-Sent Events (SSE).
* **Host Monitoring (Linux & Windows):**
  * File Integrity Monitoring (FIM) with SHA-256 hashing on critical paths (`/etc/ssh`, `/etc/sudoers.d`, `/usr/local/bin`, `~/.ssh`, `Downloads`, `Desktop`)
  * Process creation & suspicious command-line detection
  * Persistence monitoring (`systemd`, `cron`, `ld.so.preload`, `authorized_keys`)
  * External network connections, suspicious DNS/DGA queries, USB storage, and user logins
* **Active Response & Containment:**
  * **Host Network Isolation** (`isolate-host` / `unisolate-host` via `iptables`, keeping C2 reachable)
  * **Live Process Control** (`ps`, `kill`, `suspend`, `resume`)
  * **Reversible Quarantine** (`isolate <file>` with SHA-256 manifest + 1-click restore)
  * **File Deployment & Retrieval** (`deploy` to endpoints, `download`, screenshots, webcam, Chrome history)
  * **Remote Terminal** with per-agent targeting and broadcast (`All Agents`) support
* **One-Line Agent Enrollment:** Auto-compiles per-agent binaries with embedded server URL and API key, generating `curl | sudo bash` (Linux/macOS) and `irm | iex` (Windows PowerShell) installers.

---

## Setup Guide

### Environment Variables

Copy `.env.example` to `.env` and configure your values before running:

```bash
cp .env.example .env
```

| Variable | Description | Default |
| :--- | :--- | :--- |
| `SILO_PUBLIC_URL` | Public IP or domain reachable by endpoints (e.g., `http://203.0.113.10:8080`) | `http://localhost:8080` |
| `SILO_ADMIN_USER` | Dashboard login username | `admin` |
| `SILO_ADMIN_PASS` | Dashboard login password | `admin123` (local) / set in `.env` |
| `SILO_JWT_SECRET` | Secret key used to sign dashboard JWT tokens | dev secret (change in prod) |
| `SILO_CORS_ORIGINS` | Comma-separated extra allowed CORS origins | `http://localhost,http://localhost:5173` |
| `SILO_DB_PATH` | Path to SQLite database file | `logs.db` (`/app/data/logs.db` in Docker) |
| `SILO_PORT` | Server listen port | `:8080` |

---

### Option 1: Running Locally with Docker

1. **Copy `.env.example` to `.env`:**
   ```bash
   cp .env.example .env
   ```
   The default values in `.env.example` (`SILO_PUBLIC_URL=http://localhost:8080`, `SILO_ADMIN_USER=admin`, `SILO_ADMIN_PASS=silo-change-this-password`) work out of the box locally.

2. **Build and start the stack:**
   ```bash
   docker compose up -d --build
   ```

3. **Open the dashboard:**
   Visit `http://localhost/` and sign in with `SILO_ADMIN_USER` and `SILO_ADMIN_PASS` from `.env`.

---

### Option 2: Running on a Server with Docker

#### Prerequisites
* Docker & Docker Compose (`docker compose` v2+)
* Open ports `80` (Web UI) and `8080` (Agent C2 & installer API) in your firewall/security group

#### Steps
1. **Clone the repository and configure `.env`:**
   ```bash
   git clone <your-repo-url> Silo
   cd Silo
   cp .env.example .env
   ```
   Edit `.env` and set `SILO_PUBLIC_URL` to your server's public IP or domain (for example `http://203.0.113.10:8080`), add your domain/IP to `SILO_CORS_ORIGINS`, and change `SILO_ADMIN_PASS` and `SILO_JWT_SECRET`.

2. **Build and start the stack:**
   ```bash
   docker compose up -d --build
   ```
   This starts:
   * `silo-server` on port `8080` (includes `gcc` and `libpcap-dev` for on-demand Linux/Windows agent compilation, with persistent volumes `silo_data`, `silo_binaries`, `silo_uploads`).
   * `silo-frontend` (Nginx) on port `80`, proxying `/api/` to the backend.

3. **Access the dashboard:**
   Open `http://<YOUR_SERVER_IP>/` in your browser and sign in with `SILO_ADMIN_USER` and `SILO_ADMIN_PASS`.

---

### Useful Docker Commands

```bash
docker compose logs -f server   # View backend logs
docker compose logs -f frontend # View frontend/nginx logs
docker compose restart          # Restart services after .env changes
docker compose down             # Stop containers (volumes persist)
```

---

## Enrolling an Endpoint (One-Line Setup)

1. In the Silo dashboard, go to **Agents** and click **Add Agent**.
2. Enter a **Name**, select the **Operating System** (`Linux`, `Windows`, or `macOS`), and verify **Server URL** matches the address reachable by the target machine (auto-filled from `SILO_PUBLIC_URL`).
3. Click **Save** — Silo compiles a dedicated binary for that agent and displays a one-line install command:

   * **Linux / macOS (Bash):**
     ```bash
     curl -sSL http://<YOUR_SERVER_IP>:8080/agents/<id>/install | sudo bash
     ```
   * **Windows (PowerShell):**
     ```powershell
     irm http://<YOUR_SERVER_IP>:8080/agents/<id>/install.ps1 | iex
     ```

The script downloads the pre-configured agent binary, registers it as a system service (`silo-edr` on Linux via `systemd`, `SiloEDR` on Windows), and starts reporting telemetry immediately.

---

## Tech Stack

* **Backend & Agents:** Go, Gin, GORM, SQLite, gopsutil, fsnotify, gopacket
* **Frontend:** Vue 3, PrimeVue, Tailwind CSS
* **Deployment:** Docker, Docker Compose, Nginx

---

## License

MIT License
