# Video Frame Extractor CLI

A lightweight, zero-dependency Go CLI tool that wraps FFmpeg to extract individual frames from video files into organized folders as `jpg` or `png` images, with customizable FPS (capped at `120`).

Built using only the Go standard library (`flag`, `os`, `os/exec`, `path/filepath`, `strings`, `fmt`).

## Features

- **Format Selection:** Export frames as `jpg` or `png` (case-insensitive input).
- **Custom FPS Control:** Supports integer and decimal frame rates (e.g., `0.5` for 1 frame every 2 seconds) with a built-in hard cap at **120 FPS**.
- **Automatic Output Folders:** Generates a clean folder named `frames_<video_name>` by default.
- **Input Validation:** Verifies that the input file exists and is not a directory, rejects unsupported formats, and ensures FPS is greater than `0` before invoking FFmpeg.
- **Non-Interactive Overwrites:** Passes `-y` to FFmpeg so re-running the command won't hang waiting for confirmation.

## Prerequisites

- **Go** (1.26 or later recommended)
- **FFmpeg** installed and available in your system `PATH`

### Installing FFmpeg

```bash
# Windows (winget)
winget install --id=Gyan.FFmpeg -e

# macOS (Homebrew)
brew install ffmpeg

# Ubuntu / Debian
sudo apt update && sudo apt install ffmpeg
```

Verify both tools are accessible:

```bash
go version
ffmpeg -version
```

## **Setup**

Clone or navigate to the project directory and run directly, or build a standalone binary:

```bash
# Run directly
go run main.go -i sample.mp4

# Build binary (Linux / macOS)
go build -o frame-cli main.go

# Build binary (Windows)
go build -o frame-cli.exe main.go
```

## **Usage**

```bash
go run main.go [flags]
```

### **Flags**

| Flag      | Type      | Default      | Description                                                   |
| --------- | --------- | ------------ | ------------------------------------------------------------- |
| `-i`      | `string`  | `sample.mp4` | Path to the input video file                                  |
| `-fps`    | `float64` | `1.0`        | Frames per second to extract (must be `> 0`, capped at `120`) |
| `-format` | `string`  | `jpg`        | Output image format (`jpg` or `png`)                          |
| `-o`      | `string`  | _(auto)_     | Output directory (defaults to `frames_<video_name>`)          |
| `-h`      | —         | —            | Show help message and available flags                         |

### **Examples**

```bash
# Extract 1 fps as JPG into an automatic folder (frames_sample/)
go run main.go -i sample.mp4

# Extract 2 fps as PNG
go run main.go -i sample.mp4 -fps 2 -format png

# Extract 1 frame every 2 seconds (0.5 fps) into a custom nested directory
go run main.go -i clips/demo.mp4 -fps 0.5 -format jpg -o output/demo_frames

# FPS cap example (automatically clamped to 120.00 fps with a warning)
go run main.go -i short_clip.mp4 -fps 240 -format jpg
```

## **Output Naming**

Extracted frames are saved inside the target directory using zero-padded 4-digit numbering:

```plaintext
frames_sample/
├── frame_0001.jpg
├── frame_0002.jpg
├── frame_0003.jpg
└── ...
```

## **Notes**

- Extracting at high frame rates (e.g., `60`–`120` fps) on long videos will produce a large number of files and consume significant disk space, especially when using lossless `png`.
- Existing frames with matching filenames inside the target output directory will be overwritten automatically.
