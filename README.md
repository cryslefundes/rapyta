# 🐯 Rapyta

> A modern, production-ready CLI to generate secure, scalable boilerplates for Go and Python projects.

Rapyta helps developers start **backend, DevOps, and AppSec-ready projects** with best practices applied from day one: clean architecture, infrastructure foundations, and security baselines.

---

## ✨ Features

* 🚀 Generate production-ready project structures
* 🧱 Opinionated but flexible architecture
* 🐳 Docker and container best practices
* 🔐 Security-first defaults
* ⚙️ CI/CD-ready scaffolding
* 📦 Single static binary (no runtime dependencies)

---

## 📦 Installation

### Homebrew (macOS / Linux)

```bash
brew install rapyta
```

### APT (Debian / Ubuntu)

```bash
sudo apt install rapyta
```

### RPM (Fedora / RHEL)

```bash
sudo dnf install rapyta
```

### Manual

```bash
curl -L https://github.com/OWNER/REPO/releases/latest/download/rapyta_linux_amd64.tar.gz \
| tar -xz
```

---

## 🚀 Quick Start

```bash
rapyta init go my-service
cd my-service
make run
```

---

## 🧭 Philosophy

Rapyta follows the same principles used by large open-source and CNCF projects:

* Git as the source of truth
* Incremental evolution
* Secure by default
* Automation over documentation

---

## 🗂 Generated Project Structure (Go)

```text
my-service/
├── cmd/api/main.go
├── internal/
│   ├── handler/
│   ├── service/
│   └── repository/
├── docker/
│   └── Dockerfile
├── .github/workflows/ci.yml
├── go.mod
└── README.md
```

---

## 🔒 Security

Generated projects include:

* Non-root containers
* Minimal base images
* No secrets committed
* Ready-to-integrate security scans

---

## 🤝 Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](./CONTRIBUTING.md) before submitting changes.

---

## 📄 License

MIT
