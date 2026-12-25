package main

import (
	"flag"
	"fmt"
	"log"
	"os/exec"
)

func main() {

	videoInput := flag.String("i", "sample.mp4", "Input video name or directory")
	fpsInput := flag.Float64("fps", 1.0, "Number of frames per second")
	formatInput := flag.String("format", "jpg", "Output format: JPG or PNG")

	flag.Parse()

	fpsArg := fmt.Sprintf("fps=%.2f", *fpsInput)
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
