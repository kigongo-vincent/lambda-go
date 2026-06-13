package main

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/aws/aws-lambda-go/lambda"
)

type Event struct {
	Input string `json:"input"`
}

type Response struct {
	Output string `json:"output"`
}

func handler(ctx context.Context, event Event) (Response, error) {
	// Example: just check ffmpeg exists
	cmd := exec.Command("ffmpeg", "-version")
	out, err := cmd.CombinedOutput()

	if err != nil {
		return Response{}, fmt.Errorf("ffmpeg error: %v", err)
	}

	return Response{
		Output: string(out[:200]), // trimmed output
	}, nil
}

func main() {
	lambda.Start(handler)
}
