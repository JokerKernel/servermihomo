package progress

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"snailproxy/internal/terminal"
)

const renderInterval = 100 * time.Millisecond

type Writer struct {
	out         io.Writer
	label       string
	total       int64
	written     int64
	interactive bool
	color       bool
	width       int
	lastRender  time.Time
}

func NewWriter(out io.Writer, label string, total int64) *Writer {
	if label == "" {
		label = "下载进度"
	}
	writer := &Writer{
		out:         out,
		label:       label,
		total:       total,
		interactive: terminal.Interactive(out),
		color:       terminal.ColorEnabled(out),
		width:       50,
	}
	if file, ok := out.(*os.File); ok && writer.interactive {
		command := exec.Command("stty", "size")
		command.Stdin = file
		if size, err := command.Output(); err == nil {
			if fields := strings.Fields(string(size)); len(fields) == 2 {
				if columns, err := strconv.Atoi(fields[1]); err == nil && columns > 0 {
					writer.width = min(50, max(0, columns-30))
				}
			}
		}
	}
	return writer
}

func (w *Writer) Write(p []byte) (int, error) {
	w.written += int64(len(p))
	if len(p) > 0 && w.interactive && time.Since(w.lastRender) >= renderInterval {
		w.render(min(99, w.percent()))
		w.lastRender = time.Now()
	}
	return len(p), nil
}

func (w *Writer) Finish() {
	if w.interactive {
		w.render(w.percent())
		fmt.Fprintln(w.out)
		return
	}
	fmt.Fprintf(w.out, "%s · %s\n", w.label, formatBytes(w.written))
}

func (w *Writer) percent() int {
	if w.total <= 0 {
		return 0
	}
	return min(100, int(float64(w.written)*100/float64(w.total)))
}

func (w *Writer) render(percent int) {
	if w.total <= 0 {
		fmt.Fprintf(w.out, "\r已下载 %s\033[K", formatBytes(w.written))
		return
	}
	filled := w.width * percent / 100
	bar := strings.Repeat("■", filled) + strings.Repeat("･", w.width-filled)
	if w.color {
		bar = "\033[38;5;208m" + strings.Repeat("■", filled) + "\033[0m\033[2m" + strings.Repeat("･", w.width-filled) + "\033[0m"
	}
	if w.width > 0 {
		bar += " "
	}
	fmt.Fprintf(w.out, "\r%s%3d%%  %s / %s\033[K", bar, percent, formatBytes(w.written), formatBytes(w.total))
}

func formatBytes(value int64) string {
	if value < 1024 {
		return fmt.Sprintf("%d B", value)
	}
	size := float64(value)
	unit := "B"
	for _, current := range []string{"KiB", "MiB", "GiB", "TiB"} {
		size /= 1024
		unit = current
		if size < 1024 {
			break
		}
	}
	return fmt.Sprintf("%.1f %s", size, unit)
}
