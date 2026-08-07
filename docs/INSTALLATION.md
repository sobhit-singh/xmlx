# Installation Guide

This guide covers installation of xmlx from source and binary releases.

## Prerequisites

- **Binary Release**: No prerequisites needed! Single compiled binary.
- **From Source**: Go 1.22 or later, Git

## Option 1: Download Binary (Easiest)

Releases are published automatically for 6 platforms (linux/darwin/windows × amd64/arm64) as
archives (`xmlx-<os>-<arch>.tar.gz` or `.zip`) with a `SHA256SUMS.txt` checksum file. Use
the `releases/latest/download` URLs below so you always get the newest version.

### Windows

```powershell
# Download latest release
Invoke-WebRequest -Uri "https://github.com/sobhit-singh/xmlx/releases/latest/download/xmlx-windows-amd64.zip" -OutFile xmlx.zip
Expand-Archive xmlx.zip -DestinationPath .

# Add to PATH or run directly
.\xmlx-windows-amd64\xmlx.exe version
```

### macOS (Intel or Apple Silicon)

```bash
# Download and install (use xmlx-darwin-arm64 on Apple Silicon)
wget https://github.com/sobhit-singh/xmlx/releases/latest/download/xmlx-darwin-amd64.tar.gz
mkdir xmlx && tar -xzf xmlx-darwin-amd64.tar.gz -C xmlx
sudo mv xmlx/xmlx /usr/local/bin/xmlx

# Verify
xmlx version
```

### Linux (x86_64 or arm64)

```bash
# Download and install (use xmlx-linux-arm64 on ARM machines)
wget https://github.com/sobhit-singh/xmlx/releases/latest/download/xmlx-linux-amd64.tar.gz
mkdir xmlx && tar -xzf xmlx-linux-amd64.tar.gz -C xmlx
sudo mv xmlx/xmlx /usr/local/bin/xmlx

# Verify
xmlx version
```

### Verify checksums

```bash
wget https://github.com/sobhit-singh/xmlx/releases/latest/download/SHA256SUMS.txt
sha256sum -c SHA256SUMS.txt --ignore-missing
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
