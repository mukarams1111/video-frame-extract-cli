package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

func main() {

	videoInput := flag.String("i", "sample.mp4", "Input video name or directory")
	fpsInput := flag.Float64("fps", 1.0, "Number of frames per second")
	formatInput := flag.String("format", "jpg", "Output format: JPG or PNG")

	flag.Parse()

	// checking for input/video directory
	info, err := os.Stat(*videoInput)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: %s does not exist\n", *videoInput)
		} else {
			fmt.Printf("Error: Failed to retrieve %s: %v\n", *videoInput, err)
		}

		os.Exit(1)
	}
	if info.IsDir() {
		fmt.Printf("Error: %s The given path is dir not a video\n", *videoInput)
		os.Exit(1)
	}

	// checking for fps input
	targetFps := *fpsInput
	if targetFps <= 0 {
		fmt.Printf("Error: Please provide a valid FPS count (1 - 120)\n")
		os.Exit(1)
	} else if targetFps > 120 {
		fmt.Printf("Warning: FPS %.2f exceeds the limit, locking to 120.0 FPS\n", *fpsInput)
		targetFps = 120.0
	}

	// checking for desired output
	outputFormat := strings.ToLower(strings.TrimSpace(*formatInput))
	if outputFormat != "jpg" && outputFormat != "png" {
		fmt.Printf("Error: Invalid format %s, please choose either JPG or PNG\n", outputFormat)
		os.Exit(1)
	}

	fpsArg := fmt.Sprintf("fps=%.2f", targetFps)
	outputPattern := fmt.Sprintf("frame_%%04d.%s", *formatInput)

	cmd := exec.Command("ffmpeg",
		"-i", *videoInput,
		"-vf", fpsArg,
		outputPattern,
	)

	fmt.Println("Extracting frames ...")

	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Fatal("Error\n", string(output))
		return
	}

	fmt.Println("Frames extraction is successful")
}
