.PHONY: install setup check-tools

GOBIN ?= $(shell go env GOBIN)
ifeq ($(GOBIN),)
GOBIN := $(shell go env GOPATH)/bin
endif

LEFTHOOK := $(GOBIN)/lefthook
COMMITLINT := $(GOBIN)/commitlint

install:
	@echo "🔧 Installing development tools..."
	@go install github.com/evilmartians/lefthook@v1.13.6 || exit 1
	@go install github.com/conventionalcommit/commitlint@v0.10.1 || exit 1
	@$(MAKE) check-tools

check-tools:
	@echo "🔍 Verifying installed tools..."
	@test -x "$(LEFTHOOK)" || (echo "❌ lefthook not found at $(LEFTHOOK)" && exit 1)
	@test -x "$(COMMITLINT)" || (echo "❌ commitlint not found at $(COMMITLINT)" && exit 1)
	@echo "✅ All tools installed correctly"

setup: install
	@echo "🪝 Installing git hooks..."
	@$(LEFTHOOK) install || (echo "❌ Failed to install git hooks" && exit 1)
	@echo "✅ Git hooks installed"
	@echo ""
	@echo "Setup complete! Try: git commit -m 'feat(cli): test'"
	@echo ""