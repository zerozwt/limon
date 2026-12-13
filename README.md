# Limon

**Limon** (Linux Monitor) is a lightweight, zero-dependency Linux system monitor with an embedded web dashboard, written in Go. Designed for home servers, routers (e.g., OpenWrt/Debian gateways), and SBCs, it reads metrics directly from `/proc` and `/sys` without relying on heavy third-party libraries.

---

## Features

* **Zero External Dependencies:** Built purely with the Go standard library and vanilla HTML5 Canvas / JavaScript on the frontend.
* **Single Binary Deployment:** All web assets are embedded directly into the executable via Go's `embed` package.
* **On-Demand Polling & Auto-Sleep:** Automatically pauses background metric collection after 15 seconds of inactivity to keep CPU overhead near zero when no one is viewing the dashboard.
* **Comprehensive Linux Metrics:**
  * **CPU:** Processor model, per-core load gauges, and multi-sensor thermal readings (`/sys/class/hwmon` & `/sys/class/thermal`).
  * **Memory:** Total, used, buffers, cached, and reclaimable slab memory breakdown.
  * **Storage:** Physical block device usage and mount points (filtering out virtual filesystems and loop devices).
  * **Network:** Real-time RX/TX throughput (Bps) and cumulative traffic counters for physical interfaces.
  * **Dnsmasq DHCP Leases:** Automatically parses `dnsmasq` configuration files (`conf-file` and `conf-dir` supported) to display active IPv4 and IPv6 leases, resolving IPv6 MAC addresses via system NDP neighbor cache (`ip -6 neigh`) and DHCPv6 DUIDs.
* **Graceful Shutdown:** Cleanly handles `SIGINT` and `SIGTERM` signals.

---

## Quick Start

### Prerequisites

* **OS:** Linux (requires `/proc` and `/sys` filesystems)
* **Build:** Go **1.22** or later (required for `http.FileServerFS`)

### Build from Source

```bash
git clone https://github.com/zerozwt/limon.git
cd limon
go build -ldflags="-s -w" -o limon .
```

### Run

```bash
./limon
```

By default, the web dashboard is served at `http://127.0.0.1:8080`.

---

## Command-Line Options

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-host` | `127.0.0.1` | Host IP address to listen on (use `0.0.0.0` for LAN/external access) |
| `-port` | `8080` | TCP port for the web server |
| `-dnsmasq_conf` | `/etc/dnsmasq.conf` | Path to the `dnsmasq` configuration file |

### Example

```bash
./limon -host 0.0.0.0 -port 9090 -dnsmasq_conf /etc/dnsmasq.d/custom.conf
```

---

## Systemd Service (Optional)

To run Limon as a background service on startup, create `/etc/systemd/system/limon.service`:

```ini
[Unit]
Description=Limon Linux System Monitor
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/limon -host 0.0.0.0 -port 8080
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Enable and start the service:

```bash
sudo cp limon /usr/local/bin/
sudo systemctl daemon-reload
sudo systemctl enable --now limon
```

---

## HTTP Endpoints

* `GET /` — Serves the embedded web dashboard.
* `GET /stat` — Returns real-time system metrics in JSON format.

### Sample `/stat` Response

```json
{
  "cpu": {
    "model": "Intel(R) N100",
    "temperature": [
      { "name": "Package id 0 (coretemp)", "temperature": "42.0" }
    ],
    "load": [
      { "name": "cpu0", "load": "3.5" },
      { "name": "cpu1", "load": "2.0" }
    ]
  },
  "mem": {
    "total": 16184320,
    "free": 10240000,
    "available": 13500000,
    "buffers": 320000,
    "cached": 2800000,
    "sreclaimable": 180000,
    "used": 2684320
  },
  "disks": [
    {
      "device": "/dev/nvme0n1p2",
      "mount_point": "/",
      "fs_type": "ext4",
      "total_bytes": 250059350016,
      "used_bytes": 42949672960,
      "free_bytes": 194213191680
    }
  ],
  "net": [
    {
      "name": "eth0",
      "rx_bps": 1048576,
      "tx_bps": 524288,
      "rx_bytes": 10737418240,
      "tx_bytes": 5368709120
    }
  ],
  "dhcp": [
    {
      "protocol": "IPv4",
      "expire_time": "2026-12-14 08:30:00",
      "mac": "aa:bb:cc:dd:ee:ff",
      "ip": "192.168.1.100",
      "hostname": "homelab-pc",
      "client_id": "01:aa:bb:cc:dd:ee:ff"
    }
  ]
}
```

---

## License

This project is licensed under the [MIT License](LICENSE).
