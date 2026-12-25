package main

import (
	"fmt"
	"log"
	"os/exec"
)

func main() {

	cmd := exec.Command("ffmpeg",
		"-i", "sample.mp4",
		"-vf", "fps=1",
		"frame_%04d.jpg",
	)

	fmt.Println("Extracting frames ...")

	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Fatal("Error\n", string(output))
		return
	}

	fmt.Println("Frames extraction is successful")
}
