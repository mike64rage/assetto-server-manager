# Compiling Assetto Corsa Server Manager for Linux

This guide provides the exact steps to compile the Assetto Corsa Server Manager on and for Linux.

The build process produces a single, self-contained binary file containing both the backend Go server and all the compiled frontend assets (SASS, TypeScript, and HTML views) embedded inside it.

---

## Prerequisites

Before compiling, ensure you have the following installed on your build machine:

1. **Go (Golang)**: Version 1.13 or newer (Go 1.24 is fully supported).
2. **Node.js**: Version 12 or newer (Node v22 is fully supported).
3. **Make**: Standard GNU Make utility.

---

## Step-by-Step Compilation

Run the following commands sequentially from the repository root directory:

### 1. Install the Asset Embedding Tool (`esc`)
The server manager uses `esc` to embed HTML views and static files directly into the Go binary. Run this to build and install it to your Go bin:
```bash
go build -o /usr/local/bin/esc github.com/mjibson/esc
```
*(Alternatively, you can build it to your `$GOPATH/bin` or `$HOME/.local/bin` as long as it is in your system's `$PATH`)*.

### 2. Clean Existing Artifacts
Ensure any old build files and temporary assets are cleaned up:
```bash
make clean
```

### 3. Build & Minify Frontend Assets
Install Node.js dependencies and compile the SASS and TypeScript assets:
```bash
make assets
```
*(This uses Gulp with Dart Sass and Browserify under the hood to compile and minify assets into `static/css` and `static/js`)*.

### 4. Embed Assets into Go Source Code
Generate the static embed files from the compiled assets and HTML views:
```bash
go generate ./...
```

### 5. Build the Linux Binary
Now, compile the final executable specifically for Linux (64-bit AMD64) with disabled CGO for maximum compatibility across different Linux distributions:
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o server-manager ./cmd/server-manager
```

---

## Running the Compiled Binary on Linux

Once the binary is successfully compiled, copy it to your target Linux server, set permissions, and run it:

1. **Make the binary executable**:
   ```bash
   chmod +x server-manager
   ```

2. **Run the server manager**:
   ```bash
   ./server-manager
   ```

By default, the server manager will search for a `config.yml` in the same directory and launch on `http://localhost:8772`.
