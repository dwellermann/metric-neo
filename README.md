
<div align="center">
  <img src="assets/logos/logo.svg" width="160" height="160" alt="Metric Neo Logo">

  <h1>Metric Neo</h1>

  <p><strong>Offline-first chronograph data platform for shooting sports.</strong></p>

  <p>
    <img src="https://img.shields.io/badge/Status-Alpha-orange?style=flat&logo=gitbook&logoColor=white" alt="Status">
    <img src="https://img.shields.io/badge/Backend-Go-blue?style=flat&logo=go&logoColor=white" alt="Go">
    <img src="https://img.shields.io/badge/Framework-Wails_v3-CF2F36?style=flat&logo=wails&logoColor=white" alt="Wails v3">
    <img src="https://img.shields.io/badge/Frontend-Vue.js-green?style=flat&logo=vue.js&logoColor=white" alt="Vue">
    <img src="https://img.shields.io/badge/Platform-Windows%20%7C%20Ubuntu%2024%2B%20%7C%20Fedora%20%7C%20Arch-lightblue?style=flat&logo=linux" alt="Platform">
    <img src="https://img.shields.io/badge/License-GPL--3.0-orange?style=flat" alt="License">
  </p>
</div>

---

> 🇩🇪 **Note:** Source code and UI are in English. ADRs and domain specifications in `/docs` are maintained in German for the primary stakeholder group (DACH region).

## 💡 Why Metric Neo?

No usable software existed for the LMBR RS232 chronograph on Linux. What started as a small utility to capture serial data quickly escalated into a full platform — once you start tracking one rifle's performance, you want to track all of them. Metric Neo is the result of that escalation.

## ⚡ Key Features

- **Offline First / Air-Gap Ready** — No internet required. Zero telemetry.
- **Hardware Integration** — Auto-discovery of LMBR Chronographs via RS232/USB.
- **Inventory Management** — Track rifles, bows, projectiles, and maintenance intervals.
- **Analytics** — Visual comparison of shot strings to detect performance degradation.
- **Ballistics Calculator (geplant, ADR 004)** — Trajektorie, Drop, Winddrift und Click-Werte aus gemessener v0.
- **Wellermann Design System** — UI auf Vuetify0 (headless) + Wellermann-Tokens, Light/Dark.
- **Cross-Platform** — Windows 10/11 and Linux (Ubuntu 24.04+, Fedora, Arch).

## 📦 Download

Get the latest release from the [GitHub Releases page](../../releases/latest).

| Platform | File |
|---|---|
| Windows 10/11 | `metric-neo_VERSION_windows_amd64.exe` |
| Ubuntu 24.04+ / Debian | `metric-neo_VERSION_ubuntu24_amd64.deb` |
| Fedora | `metric-neo_VERSION_fedora_amd64.rpm` |
| Arch Linux | `metric-neo_VERSION_arch_amd64.pkg.tar.zst` |

## 🚀 Getting Started

**Linux (Ubuntu 24.04+)**
```bash
sudo apt install ./metric-neo_*_ubuntu24_amd64.deb   # zieht libwebkit2gtk-6.0-0 + libgtk-4-0 automatisch
metric-neo
```

> **Runtime-Dep Linux:** Wails v3 braucht GTK4 + WebKitGTK 6.0 (`libwebkit2gtk-6.0-0`, `libgtk-4-0` bzw. `webkitgtk-6.0`/`gtk4` unter Arch). Ohne systemweite Installation startet `software/run.sh` die App über einen User-Namespace (kein root nötig).

**Linux (Fedora)**
```bash
sudo dnf install metric-neo_*_fedora_amd64.rpm
metric-neo
```

**Linux (Arch)**
```bash
sudo pacman -U metric-neo_*_arch_amd64.pkg.tar.zst
metric-neo
```

**Windows** — Download the `.exe` and run directly. No installer required.

## 🛡️ Security & Privacy

Built with a "Linux First" mindset. No cloud services, no CDN dependencies, no telemetry. Data is stored locally as human-readable JSON files under full user control.

## 🔧 Build from Source

```bash
# Voraussetzungen: Go 1.26+, Node 22+, Wails v3 CLI, GTK4/WebKitGTK-6.0-Dev-Pakete
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
sudo pacman -S webkitgtk-6.0 gtk4        # Arch/CachyOS  (apt: libwebkitgtk-6.0-dev libgtk-4-dev)

cd software
wails3 build        # Binary nach software/bin/metric-neo
./run.sh            # starten (funktioniert auch ohne systemweites webkitgtk-6.0)
```

Dev-Modus mit Hot Reload: `wails3 dev`. Build-System: `Taskfile.yml` (`wails3 task build|dev|package`).

## 📚 Documentation

- [Architecture Decision Records (German)](./docs/adr)
- [Roadmap](./docs/ROADMAP.md)
- [User Manual](./docs/user-manual.md)

## 📄 License

Distributed under the **GNU GPL-3.0**. See [LICENSE](LICENSE) for details.
