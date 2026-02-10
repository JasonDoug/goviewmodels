# Installation Guide

## Prerequisites

- Go 1.21 or higher
- Git

## Installation Methods

### 1. Using Go Install (Recommended)

The easiest way to install goviewmodels is using `go install`:

```bash
go install github.com/JasonDoug/goviewmodels@latest
```

This will download, compile, and install the latest version of goviewmodels to your `$GOPATH/bin` directory.

### 2. Building from Source

#### Clone the Repository

```bash
git clone https://github.com/JasonDoug/goviewmodels.git
cd goviewmodels
```

#### Build the Binary

```bash
go build -o goviewmodels .
```

#### Install System-wide (Optional)

```bash
sudo cp goviewmodels /usr/local/bin/
```

Or install to your personal bin directory:

```bash
cp goviewmodels ~/bin/
```

Make sure `~/bin` is in your `$PATH`.

### 3. Download Pre-built Binaries

Check the [Releases](https://github.com/JasonDoug/goviewmodels/releases) page for pre-built binaries for your platform.

## Verification

After installation, verify that goviewmodels is working correctly:

```bash
goviewmodels --help
```

You should see the help output showing available commands.

## First Run

To start using goviewmodels:

1. Run the interactive TUI:
   ```bash
   goviewmodels
   ```

2. Or list models in your terminal:
   ```bash
   goviewmodels list
   ```

3. Or scan for models:
   ```bash
   goviewmodels scan
   ```

## Configuration

goviewmodels will automatically create a configuration directory at `~/.goviewmodels/` on first run. You can customize the configuration by editing `~/.goviewmodels/config.json`.

## Troubleshooting

### Command Not Found

If you get a "command not found" error after installation:

1. Check that Go is properly installed:
   ```bash
   go version
   ```

2. Verify that `$GOPATH/bin` is in your `$PATH`:
   ```bash
   echo $PATH
   ```

3. If needed, add Go's bin directory to your PATH by adding this line to your shell profile (`~/.bashrc`, `~/.zshrc`, etc.):
   ```bash
   export PATH=$PATH:$(go env GOPATH)/bin
   ```

### Permission Denied

If you encounter permission issues:

1. Make sure the binary has execute permissions:
   ```bash
   chmod +x goviewmodels
   ```

2. If installing system-wide, you may need to use `sudo`:
   ```bash
   sudo cp goviewmodels /usr/local/bin/
   ```

### Build Errors

If you encounter build errors:

1. Ensure you have Go 1.21 or higher:
   ```bash
   go version
   ```

2. Make sure all dependencies are downloaded:
   ```bash
   go mod tidy
   ```

3. Try building with verbose output to see detailed errors:
   ```bash
   go build -v -o goviewmodels .
   ```

## Platform-Specific Notes

### Linux

No special considerations. The standard installation methods should work.

### macOS

No special considerations. The standard installation methods should work.

### Windows

When building on Windows, you may need to specify the `.exe` extension:

```bash
go build -o goviewmodels.exe .
```

The application should work in Windows Terminal or other modern terminal emulators that support ANSI escape sequences.