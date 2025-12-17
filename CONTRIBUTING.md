# Contributing to the Project

Thank you for considering contributing to this project! 🚀

This repository contains a **CLI for generating production-ready boilerplates** (Go and Python), focused on **clean architecture, security, and infrastructure from day one**.

This document defines **how to contribute**, **code standards**, **commit conventions**, and **best practices** to keep the project scalable, secure, and maintainable.

---

## 📌 Project Overview

* CLI written in Go
* Generation of boilerplates (Go / Python)
* Evolutionary templates (architecture first, infra and security later)
* Target audience: backend developers, DevOps, and AppSec engineers

---

## ⚙️ Initial Setup (Required)

This project uses **Lefthook** to enforce quality gates locally (linting, formatting, security checks, and commit message validation).

Before making any commit, you **must run**:

```bash
make setup
```

This command will:

* Install required development tools (Lefthook, Commitlint)
* Install and activate Git hooks

> ⚠️ Commits may fail if hooks are not installed. This is intentional to protect code quality.

---

## 🧭 Contribution Flow

1. Fork the repository
2. Create a branch from `main`
3. Make commits following the convention below
4. Open a Pull Request clearly describing the change
5. Wait for review

---

## 🌱 Branching Strategy

* `main`: always stable and production-ready
* `feature/<name>`: new features
* `fix/<name>`: bug fixes
* `chore/<name>`: maintenance and tooling

Example:

```bash
feature/template-go
```

---

## 📝 Commit Convention

This project follows **Conventional Commits**, extended for CLI, templates, infrastructure, and security.

### Commit structure

```text
<type>(scope): short imperative message
```

### Allowed types

* `feat`: new functionality
* `fix`: bug fix
* `scaffold`: creation or modification of templates
* `infra`: infrastructure (Docker, Kubernetes, Terraform, Helm)
* `security`: security improvements
* `ci`: pipelines and automation
* `docs`: documentation
* `refactor`: refactoring without behavior change
* `chore`: general maintenance
* `deps`: dependency updates

### Common scopes

* `cli`
* `template-go`
* `template-python`
* `docker`
* `kubernetes`
* `helm`
* `ci`
* `security`
* `docs`

### Valid examples

```bash
scaffold(template-go): add base project structure
infra(docker): add multi-stage Dockerfile
security(template-go): remove root execution
feat(cli): add init command
```

Commit messages are validated automatically via **Commitlint**.

---

## 🔖 Versioning

We use **Semantic Versioning (SemVer)** and automated releases:

* `fix` → patch (`1.0.1`)
* `feat` → minor (`1.1.0`)
* `BREAKING CHANGE` → major (`2.0.0`)

Versions, changelogs, and tags are managed automatically via release tooling.

---

## 🪝 Git Hooks & Quality Gates

Git hooks are managed using **Lefthook** and include:

* `pre-commit`: formatting, linting, security checks, tests
* `commit-msg`: commit message validation
* `pre-push`: full test suite, build, vulnerability checks

These hooks:

* Prevent broken or insecure code from being committed
* Enforce consistent commit history
* Reduce CI failures

Do **not** bypass hooks unless explicitly instructed by a maintainer.

---

## 📂 Code Organization

* CLI code lives in `cmd/` and `internal/`
* Templates are versioned in dedicated directories
* Templates must be independent and self-contained

---

## 🧪 Tests

* Tests are encouraged for new features
* Template changes should include basic validation when possible

---

## 📚 Documentation

Any new functionality must:

* Update `README.md`
* Include usage examples when applicable

---

## 🐛 Issues

Use GitHub Issues for:

* Bugs
* Feature requests
* Technical discussions

Always describe:

* Context
* Expected behavior
* Current behavior

Issues labeled **`good first issue`** are suitable for newcomers.

---

## 🙌 Code of Conduct

This project values a respectful, inclusive, and collaborative environment.

---

Thank you for contributing! 💙
