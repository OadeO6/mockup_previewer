# Markdown Preview Tool

A simple tool that converts **Markdown** into **HTML** and opens it in your default browser.
Supports **Linux**, **macOS**, and **Windows**.

---

## Features
- Convert Markdown (`.md`) to sanitized HTML
- Open preview in default browser
- Custom template support (`.Title` and `.Body`)
- Linux-only watcher script to auto-reload on file changes

---

## Installation

Download the prebuilt binary for your operating system from [Releases](./releases):

- **Linux (x86_64)** → `prv-linux`
- **macOS (Intel)** → `prv-darwin`
- **macOS (Apple Silicon M1/M2)** → `prv-darwin-arm64`
- **Windows (x86_64)** → `prv.exe`

Or build from source:

```sh
go build -o prv main.go
````

---

## Usage

```sh
./prv -f README.md
```

Options:

* `-f <file>` → Markdown file (**required**)
* `-t <template>` → Custom HTML template (optional)
* `-s` → Skip auto-preview

---

## Watcher (Linux only)

Auto-reload on changes:

```sh
./autopreview.sh README.md
```

---

## Temp File Cleaner (Linux only)

Delete generated temp files:

```sh
./clear_temp_file.sh
```

---
