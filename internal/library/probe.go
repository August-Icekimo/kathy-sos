// Package library builds an offline index from read-only source directories.
package library

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Tags struct {
	Title  string `json:"title,omitempty"`
	Artist string `json:"artist,omitempty"`
	Album  string `json:"album,omitempty"`
}

type Audio struct {
	Index    int    `json:"index"`
	Codec    string `json:"codec_name"`
	Rate     string `json:"sample_rate"`
	Channels int    `json:"channels"`
	Duration string `json:"duration,omitempty"`
	Tags     Tags   `json:"tags,omitempty"`
}

type Metadata struct {
	Format struct {
		Duration string `json:"duration,omitempty"`
		Tags     Tags   `json:"tags"`
	} `json:"format"`
	Streams []Audio `json:"streams"`
}

func demuxer(ext string) string {
	switch strings.ToLower(ext) {
	case ".mp3":
		return "mp3"
	case ".mp4", ".m4a":
		return "mov"
	case ".flac":
		return "flac"
	case ".wav":
		return "wav"
	case ".ogg", ".opus":
		return "ogg"
	}
	return ""
}

// Probe the already-open regular file. The Linux descriptor path preserves
// seeking for MP4 files with metadata at the end, without reopening by name.
func probe(ctx context.Context, binary string, file *os.File, format string) (Metadata, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-v", "error",
		"-protocol_whitelist", "file", "-f", format, "-select_streams", "a",
		"-show_entries", "stream=index,codec_name,channels,sample_rate,duration:stream_tags=title,artist,album:format=duration:format_tags=title,artist,album",
		"-of", "json", "/proc/self/fd/3")
	cmd.ExtraFiles = []*os.File{file}
	var data Metadata
	out, err := cmd.Output()
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(out, &data)
	return data, err
}
