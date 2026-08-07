# Installation Guide

This guide covers installation of xmlx from source and binary releases.

## Prerequisites

- **Binary Release**: No prerequisites needed! Single compiled binary.
- **From Source**: Go 1.22 or later, Git

## Option 1: Download Binary (Easiest)

### Windows

```powershell
# Download latest release
$url = "https://github.com/sobhit-singh/xmlx/releases/download/v0.1.0/xmlx-windows-amd64.exe"
Invoke-WebRequest -Uri $url -OutFile xmlx.exe

# Add to PATH or run directly
.\xmlx.exe --version
```

### macOS

```bash
# Download and install
wget https://github.com/sobhit-singh/xmlx/releases/download/v0.1.0/xmlx-darwin-amd64
chmod +x xmlx-darwin-amd64
sudo mv xmlx-darwin-amd64 /usr/local/bin/xmlx

# Verify
xmlx --version
```

### Linux

```bash
# Download and install
wget https://github.com/sobhit-singh/xmlx/releases/download/v0.1.0/xmlx-linux-amd64
chmod +x xmlx-linux-amd64
sudo mv xmlx-linux-amd64 /usr/local/bin/xmlx

# Verify
xmlx --version
```

## Option 2: From Source

### Clone Repository

```bash
git clone https://github.com/sobhit-singh/xmlx.git
cd xmlx
```

### Build

```bash
# Development build
make build
./bin/xmlx --version

# Production build (with optimizations)
make build
strip bin/xmlx  # Optional: reduce binary size
```

### Install

```bash
# Install to $GOPATH/bin
make install

# Verify
xmlx --version
```

## Option 3: Using Go

```bash
# Install latest version
go install github.com/sobhit-singh/xmlx/cmd/xmlx@latest

# Install specific version
go install github.com/sobhit-singh/xmlx/cmd/xmlx@v0.1.0

# Verify
xmlx --version
```

## Option 4: Using Homebrew (macOS)

```bash
# Add tap (once)
brew tap xmlx/xmlx

# Install
brew install xmlx

# Verify
xmlx --version

# Update
brew upgrade xmlx
```

## Option 5: Using Docker

```bash
# Pull image
docker pull xmlx/xmlx:latest

# Run command
docker run --rm xmlx/xmlx:latest format < input.xml > output.xml

# Or with volume mount
docker run --rm -v $(pwd):/data xmlx/xmlx:latest format /data/input.xml
```

## Verify Installation

```bash
# Check version
xmlx --version

# Show help
xmlx --help

# Run basic command
xmlx validate /path/to/file.xml
```

## Uninstall

### From Binary (Windows, macOS, Linux)

Simply delete the executable or remove from PATH.

### From Homebrew (macOS)

```bash
brew uninstall xmlx
```

### From Go Install

```bash
rm $(go env GOPATH)/bin/xmlx
```

## Troubleshooting

### "command not found: xmlx"

**Solution**: Ensure the binary location is in your PATH

- **macOS/Linux**: `export PATH="/usr/local/bin:$PATH"`
- **Windows**: Add binary directory to System PATH

### "Permission denied"

**Solution**: Make binary executable

```bash
chmod +x xmlx-linux-amd64
```

### Version mismatch

**Solution**: Reinstall from specific version

```bash
# From source
git checkout v0.1.0
make build

# Using Go
go install github.com/sobhit-singh/xmlx/cmd/xmlx@v0.1.0
```

## Next Steps

1. Read the [README](../README.md)
2. Try the [Quick Start](../scripts/quickstart.sh)
3. Check [Examples](../examples/)
4. Read the [Documentation](../docs/)

## Getting Help

- 📖 [Full Documentation](../docs/)
- 💬 [GitHub Discussions](https://github.com/sobhit-singh/xmlx/discussions)
- 🐛 [Report Issues](https://github.com/sobhit-singh/xmlx/issues)
