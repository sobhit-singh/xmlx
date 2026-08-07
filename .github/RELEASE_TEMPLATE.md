# xmlx __VERSION__ — released automatically

Built for 6 platforms: linux/darwin/windows × amd64/arm64.
Every archive contains the binary, README, LICENSE, and CHANGELOG.

### Install

**Linux / macOS (amd64 or arm64)**

```bash
# x86_64
curl -fsSL -o xmlx.tar.gz "https://github.com/sobhit-singh/xmlx/releases/latest/download/xmlx-linux-amd64.tar.gz"
# or: xmlx-darwin-amd64.tar.gz, xmlx-darwin-arm64.tar.gz, xmlx-linux-arm64.tar.gz
tar -xzf xmlx.tar.gz
sudo mv xmlx-linux-amd64/xmlx /usr/local/bin/xmlx
```

**Windows** — download `xmlx-windows-amd64.zip` (or `xmlx-windows-arm64.zip`), extract, and put the `xmlx.exe` inside the `xmlx-windows-amd64` folder anywhere on your PATH.

**Go users**

```bash
go install github.com/sobhit-singh/xmlx/cmd/xmlx@latest
```

### Verify the checksums

```bash
# download SHA256SUMS.txt next to your archive and run:
sha256sum -c SHA256SUMS.txt --ignore-missing
```

### What's new

<!-- GitHub appends the auto-generated patch notes (conventional commits since the previous tag) here. -->
