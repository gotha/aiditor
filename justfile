# Aiditor - Agent Prompt Capture & Analysis System

# Binary name
binary := "aiditor"
build_dir := "build"

# Default recipe - show help
default:
    @just --list

# Build the binary
build:
    @mkdir -p {{build_dir}}
    go build -ldflags "-s -w" -o {{build_dir}}/{{binary}} ./cmd/aiditor

# Install the binary to GOPATH/bin
install:
    go install ./cmd/aiditor

# Build and run the binary
run: build
    ./{{build_dir}}/{{binary}}

# Run all tests
test:
    go test -v -race -cover ./...

# Run unit tests only
test-unit:
    go test -v -race -cover ./tests/unit/...

# Run integration tests only
test-integration:
    go test -v -race -cover ./tests/integration/...

# Run tests with coverage report
test-coverage:
    go test -v -race -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html
    @echo "Coverage report: coverage.html"

# Run linters
lint:
    golangci-lint run ./...

# Run linters and fix issues
lint-fix:
    golangci-lint run --fix ./...

# Run go vet
vet:
    go vet ./...

# Format code
fmt:
    go fmt ./...
    goimports -w .

# Tidy and verify dependencies
tidy:
    go mod tidy
    go mod verify

# Clean build artifacts
clean:
    rm -rf {{build_dir}}
    rm -f coverage.out coverage.html

# Run lint, test, and build (development workflow)
dev: lint test build

# Generate CA certificate
ca-generate: build
    ./{{build_dir}}/{{binary}} ca install --generate

# Install CA certificate to macOS system trust store (requires sudo)
ca-install: build
    #!/usr/bin/env bash
    set -euo pipefail
    CA_CERT="$HOME/.aiditor/ca.crt"
    if [ ! -f "$CA_CERT" ]; then
        echo "CA certificate not found. Generating..."
        ./{{build_dir}}/{{binary}} ca install --generate
    fi
    echo "Installing CA certificate to system trust store..."
    sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain "$CA_CERT"
    echo "CA certificate installed. You may need to restart browsers/apps."

# Start the capture proxy
start: build
    ./{{build_dir}}/{{binary}} start

# Stop the capture proxy
stop: build
    ./{{build_dir}}/{{binary}} stop

# Show proxy status
status: build
    ./{{build_dir}}/{{binary}} status

# List fingerprints
fingerprints: build
    ./{{build_dir}}/{{binary}} fingerprint list

# Show help for aiditor CLI
help: build
    ./{{build_dir}}/{{binary}} --help

# Enable system proxy on macOS (requires sudo)
proxy-on:
    #!/usr/bin/env bash
    set -euo pipefail
    # Get the active network interface name from routing table
    IFACE=$(route get default 2>/dev/null | awk '/interface:/{print $2}')
    # Map interface (e.g., en0) to network service name (e.g., Wi-Fi)
    SERVICE=$(networksetup -listallhardwareports | awk -v iface="$IFACE" '/Hardware Port:/{port=$3; for(i=4;i<=NF;i++) port=port" "$i} /Device:/{if($2==iface) print port}')
    if [ -z "$SERVICE" ]; then
        echo "Could not detect active network service. Defaulting to Wi-Fi."
        SERVICE="Wi-Fi"
    fi
    echo "Enabling proxy on $SERVICE ($IFACE)..."
    sudo networksetup -setwebproxy "$SERVICE" 127.0.0.1 8080
    sudo networksetup -setsecurewebproxy "$SERVICE" 127.0.0.1 8080
    echo "System proxy enabled: http://127.0.0.1:8080"

# Disable system proxy on macOS (requires sudo)
proxy-off:
    #!/usr/bin/env bash
    set -euo pipefail
    IFACE=$(route get default 2>/dev/null | awk '/interface:/{print $2}')
    SERVICE=$(networksetup -listallhardwareports | awk -v iface="$IFACE" '/Hardware Port:/{port=$3; for(i=4;i<=NF;i++) port=port" "$i} /Device:/{if($2==iface) print port}')
    if [ -z "$SERVICE" ]; then
        SERVICE="Wi-Fi"
    fi
    echo "Disabling proxy on $SERVICE ($IFACE)..."
    sudo networksetup -setwebproxystate "$SERVICE" off
    sudo networksetup -setsecurewebproxystate "$SERVICE" off
    echo "System proxy disabled"

# Show current proxy status
proxy-status:
    #!/usr/bin/env bash
    IFACE=$(route get default 2>/dev/null | awk '/interface:/{print $2}')
    SERVICE=$(networksetup -listallhardwareports | awk -v iface="$IFACE" '/Hardware Port:/{port=$3; for(i=4;i<=NF;i++) port=port" "$i} /Device:/{if($2==iface) print port}')
    if [ -z "$SERVICE" ]; then
        SERVICE="Wi-Fi"
    fi
    echo "Proxy status for $SERVICE ($IFACE):"
    networksetup -getwebproxy "$SERVICE"
    networksetup -getsecurewebproxy "$SERVICE"
