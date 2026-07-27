<div align="center">

# 📊 Log Analyzer

### A lightweight, zero-dependency log analysis tool — built in Go.

`Parse` → `Analyze` → `Report`, in one clean binary.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Dependencies](https://img.shields.io/badge/Dependencies-Zero-blueviolet?style=for-the-badge)
![Status](https://img.shields.io/badge/Status-Production%20Ready-success?style=for-the-badge)

</div>

---

## ✨ Why Log Analyzer?

Log files are noisy. Log Analyzer turns raw, unstructured log lines into a **readable, actionable summary** — no config files, no dependencies, no runtime overhead. Just a single Go binary that does one job, and does it well.

<table>
<tr>
<td width="50%" valign="top">

### 🔒 Built for Security & Ops
Designed around real workflows — audit trails, incident triage, and compliance reporting.

</td>
<td width="50%" valign="top">

### ⚡ Zero Dependencies
Pure Go standard library. One binary. No `npm install`, no `pip freeze`, no surprises.

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🧩 Pipeline Architecture
Four clean stages — Read → Parse → Analyze → Report — each independently testable.

</td>
<td width="50%" valign="top">

### 🛡️ Resilient by Design
Malformed lines don't crash the run. Errors are wrapped, logged, and recoverable.

</td>
</tr>
</table>

---

## 🚀 Quick Start

```bash
# 1. Clone
git clone <repository-url>
cd log-analyzer

# 2. Build
go build -o log-analyzer

# 3. Run
./log-analyzer security.log
```

**Requires:** Go 1.21+ ([download here](https://go.dev/dl/))

---

## 📸 Preview

<div align="center">

```
📊 Log Level Summary
────────────────────────────────────────
ERROR     3   42.9%  ████████████████████
WARNING   1   14.3%  ██████
INFO      2   28.6%  █████████████
DEBUG     1   14.3%  ██████
────────────────────────────────────────
TOTAL: 7 log entries
```

</div>

---

## 🏗️ Architecture

Log Analyzer follows a strict **pipeline pattern** — data flows one direction, through four single-responsibility stages:

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   📂 READ    │ ──▶ │  🔍 PARSE    │ ──▶ │ 📈 ANALYZE   │ ──▶ │ 🖨️  REPORT    │
│  Load file   │     │ Line → struct│     │ Count levels │     │ Print summary│
└──────────────┘     └──────────────┘     └──────────────┘     └──────────────┘
```

Each arrow is a function boundary. Each stage can be tested — and replaced — without touching the others.

---

## 🧠 Technical Spec

<details>
<summary><b>📥 Input Format</b> — click to expand</summary>

<br>

Each log line follows a fixed schema:

```
<TIMESTAMP> <LEVEL> <SERVICE> <MESSAGE>
```

| Field | Format | Example |
|---|---|---|
| **Timestamp** | RFC3339 | `2026-07-13T10:15:32Z` |
| **Level** | Case-insensitive, normalized | `ERROR`, `WARNING`, `INFO`, `DEBUG` |
| **Service** | Source system | `sshd`, `nginx`, `kubelet` |
| **Message** | Free text | Everything else on the line |

</details>

<details>
<summary><b>📤 Output Format</b> — click to expand</summary>

<br>

Every report includes:

- ✅ **Count per level** — absolute frequency
- ✅ **Percentage** — relative distribution
- ✅ **Bar chart** — scaled to the highest count
- ✅ **Total** — aggregate entry count

</details>

<details>
<summary><b>🚦 Exit Codes</b> — click to expand</summary>

<br>

| Code | Meaning |
|:---:|---|
| `0` | ✅ Success — analysis completed |
| `1` | ❌ Error — bad arguments, missing file, or no valid entries |

</details>

---

## 📂 Project Structure

```
log-analyzer/
├── main.go          🚪 Entry point & orchestration
├── models.go        📦 LogEntry schema
├── parser.go        🔍 Log line → struct
├── analyzer.go      📈 Frequency analysis (CountLevels)
├── report.go        🖨️  Summary report generation
├── file.go          📂 File I/O
├── security.log     🧪 Sample data
├── README.md        📘 You are here
├── notes.md         📓 Personal learning notes
└── go.mod           ⚙️  Module definition
```

---

## 🎯 Design Philosophy

> **Do one thing. Do it well. Fail gracefully.**

| Principle | How it shows up |
|---|---|
| 🧭 **Unix philosophy** | Plain text in, plain text out, meaningful exit codes |
| 🎯 **Single responsibility** | `ParseLog()`, `CountLevels()`, `PrintSummary()` — one job each |
| 🛡️ **Error resilience** | Bad lines go to `stderr`; the run continues |
| 🏭 **Production-minded** | No deps, `defer`-guaranteed cleanup, deterministic ordering |

---

## 🗺️ Roadmap

| Version | Feature | Status |
|:---:|---|:---:|
| `v1.1` | Read from `stdin` (pipe support) | 🔜 Planned |
| `v1.2` | Configurable severity ordering | 🔜 Planned |
| `v1.3` | JSON / CSV export | 🔜 Planned |
| `v2.0` | Real-time tailing (`-f` flag) | 🧭 Future |
| `v2.1` | CloudWatch / S3 / Kubernetes integration | 🧭 Future |

---

## 🤝 Contributing

1. Fork the repo
2. `git checkout -b feature/your-feature`
3. Commit with clear messages
4. Open a Pull Request

Please make sure existing tests pass before submitting.

---

## 📄 License

Released under the **MIT License** — see [LICENSE](LICENSE) for details.

---

<div align="center">

**Built by SecEngineerX** — Cloud Security Architect in training ☁️🔐

*"Every log tells a story. We just make it readable."*

</div>