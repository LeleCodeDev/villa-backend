// Package video
package video

import (
	"context"
	"io"
	"log"
	"mime/multipart"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	appError "github.com/lelecodedev/villa-backend/internal/apperror"
	"github.com/lelecodedev/villa-backend/internal/media"
)

type SaveOptions struct {
	media.Rules
	MaxWidth int
	CRF      int
	Timeout  time.Duration
}

func DefaultOptions() SaveOptions {
	return SaveOptions{
		Rules: media.Rules{
			MaxSizeBytes: 250 * 1024 * 1024,
			AllowedExts:  []string{"mp4", "mov", "webm"},
		},
		MaxWidth: 1280,
		CRF:      28,
		Timeout:  5 * time.Minute,
	}
}

func SaveRaw(basePath string, fh *multipart.FileHeader, opts SaveOptions) (string, error) {
	ext, err := media.Validate("video", fh, opts.Rules)
	if err != nil {
		return "", err
	}

	return media.SaveRaw(basePath, fh, ext)
}

func Compress(inPath, basePath string, opts SaveOptions) (string, error) {
	tmpDir, err := os.MkdirTemp("", "video-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	outPath := filepath.Join(tmpDir, "out.mp4")
	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg", "-y", "-i", inPath,
		"-vf", "scale='min("+strconv.Itoa(opts.MaxWidth)+",iw)':-2",
		"-c:v", "libx264", "-crf", strconv.Itoa(opts.CRF), "-preset", "veryfast",
		"-c:a", "aac", "-b:a", "96k",
		"-movflags", "+faststart",
		outPath,
	)

	t := time.Now()
	out, err := cmd.CombinedOutput()
	log.Printf("ffmpeg took %s", time.Since(t))
	if err != nil {
		log.Printf("ffmpeg error: %v\n%s", err, out)
		return "", appError.BadRequest("Uploaded file is not a valid video")
	}

	return media.Write(basePath, media.UniqueName("mp4"), func(w io.Writer) error {
		f, err := os.Open(outPath)
		if err != nil {
			return err
		}

		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	})
}
