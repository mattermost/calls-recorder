package main

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/mattermost/calls-recorder/cmd/recorder/config"

	"github.com/stretchr/testify/require"
)

// TestTranscoderInImage needs Xvfb, pulseaudio and ffmpeg from the recorder image, so the
// docker-build CI job runs it there; elsewhere it is skipped.
func TestTranscoderInImage(t *testing.T) {
	if os.Getenv("RECORDER_IMAGE_TEST") == "" {
		t.Skip("RECORDER_IMAGE_TEST is not set")
	}

	cfg := config.RecorderConfig{
		SiteURL:     "http://localhost:8065",
		CallID:      "8w8jorhr7j83uqr6y1st894hqe",
		PostID:      "udzdsg7dwidbzcidx5khrf8nee",
		RecordingID: "67t5u6cmtfbb7jug739d43xa9e",
		AuthToken:   "qj75unbsef83ik9p7ueypb6iyw",
	}
	cfg.SetDefaults()

	displayServer, err := runDisplayServer(cfg.Width, cfg.Height)
	require.NoError(t, err)
	defer func() {
		_ = displayServer.Process.Signal(syscall.SIGTERM)
		_ = displayServer.Wait()
	}()
	require.Eventually(t, func() bool {
		conn, err := net.Dial("unix", "@/tmp/.X11-unix/X"+strconv.Itoa(displayID))
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 10*time.Second, 100*time.Millisecond, "display server did not start")

	rec := &Recorder{cfg: cfg, transcoderStoppedCh: make(chan struct{})}
	dst := filepath.Join(t.TempDir(), "recording.mp4")
	require.NoError(t, rec.runTranscoder(dst))

	time.Sleep(2 * time.Second)
	require.NoError(t, rec.transcoder.Process.Signal(syscall.SIGTERM))
	_ = rec.transcoder.Wait()
	<-rec.transcoderStoppedCh

	info, err := os.Stat(dst)
	require.NoError(t, err)
	require.Positive(t, info.Size())
}
