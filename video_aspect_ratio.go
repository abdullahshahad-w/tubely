package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os/exec"
)

func GetVideoAspectRatio(filepath string) (string, error) {
	args := []string{"-v", "error", "-print_format", "json", "-show_streams", filepath}
	cmd := exec.Command("ffprobe", args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	type ffprobeOutput struct{
		Streams	[]struct{
			CodecType	string	`json:"codec_type"`
			Width		int		`json:"width"`
			Height		int		`json:"height"`
		}						`json:"streams"`
	}

	var streams ffprobeOutput
	if err = json.Unmarshal(buf.Bytes(), &streams); err != nil {
		return  "", err
	}

	for _, stream := range streams.Streams {
		if stream.CodecType == "video" {
		 	height := stream.Height
			width := stream.Width
			return getRatio(height, width), nil
		}
	} 

	return "other", nil

}

func getRatio(height, width int) string {
	if width <= 0 || height <= 0 {
        return "other"
    }

    ratio := float64(width) / float64(height)

    if math.Abs(ratio-(16.0/9.0)) < 0.02 {
        return "16:9"
    }

    if math.Abs(ratio-(9.0/16.0)) < 0.02 {
        return "9:16"
    }

    return "other"
}