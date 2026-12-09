package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// audioInfo is the first audio stream as ffprobe reports it.
type audioInfo struct {
	Codec      string `json:"codec_name"`
	SampleRate string `json:"sample_rate"`
	Channels   int    `json:"channels"`
	BitRate    string `json:"bit_rate"`
}

// measurement is the loudnorm first-pass JSON.
type measurement struct {
	InputI       string `json:"input_i"`
	InputTP      string `json:"input_tp"`
	InputLRA     string `json:"input_lra"`
	InputThresh  string `json:"input_thresh"`
	TargetOffset string `json:"target_offset"`
}

type result struct {
	lufs, peak, gain string
	skipped          string
	changed          bool
	err              error
}

func (r result) status() string {
	switch {
	case r.err != nil:
		return "error: " + r.err.Error()
	case r.skipped != "":
		return "skip: " + r.skipped
	case r.changed:
		return "normalized"
	default:
		return "would normalize"
	}
}

func processFile(ctx context.Context, o options, rel string) result {
	res := result{lufs: "-", peak: "-", gain: "-"}
	path := filepath.Join(o.media, filepath.FromSlash(rel))
	if _, err := os.Stat(path); err != nil {
		res.err = errors.New("missing file")
		return res
	}
	info, err := probeAudio(ctx, path)
	if err != nil {
		res.err = err
		return res
	}
	if info == nil {
		res.skipped = "no audio"
		return res
	}
	m, err := measure(ctx, path, o)
	if err != nil {
		res.err = err
		return res
	}
	in, _ := strconv.ParseFloat(m.InputI, 64)
	tp, _ := strconv.ParseFloat(m.InputTP, 64)
	res.lufs = fmt.Sprintf("%.1f", in)
	res.peak = fmt.Sprintf("%.1f", tp)
	if math.IsInf(in, -1) || in < -70 {
		res.skipped = "silent"
		return res
	}
	res.gain = fmt.Sprintf("%+.1f dB", o.target-in)
	if !o.force && withinTarget(in, tp, o) {
		res.skipped = "already at target"
		return res
	}
	if !o.force && peakLimited(in, tp, o) {
		res.skipped = "peak-limited, cannot get louder"
		return res
	}
	if !o.apply {
		return res
	}
	if err := apply(ctx, o, rel, path, info, m); err != nil {
		res.err = err
		return res
	}
	res.changed = true
	return res
}

// apply re-encodes one clip. It encodes from the original in the backup
// folder when the current file is our own earlier output, so a clip is never
// more than one lossy encode away from its source.
func apply(ctx context.Context, o options, rel, path string, info *audioInfo, m measurement) error {
	p, err := planSource(o, rel, path)
	if err != nil {
		return err
	}
	if p.fromBackup {
		info, err = probeAudio(ctx, p.src)
		if err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		if info == nil {
			return errors.New("backup has no audio")
		}
		if m, err = measure(ctx, p.src, o); err != nil {
			return fmt.Errorf("backup: %w", err)
		}
	}
	tmp, err := encode(ctx, p.src, path, info, m, o)
	if err != nil {
		return err
	}
	if p.refreshBackup {
		if err := copyFile(path, p.backup); err != nil {
			_ = os.Remove(tmp)
			return fmt.Errorf("backup: %w", err)
		}
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace: %w", err)
	}
	return o.manifest.record(rel, path)
}

func withinTarget(lufs, truePeak float64, o options) bool {
	return math.Abs(lufs-o.target) <= o.tolerance && truePeak <= o.truePeak+0.5
}

// peakLimitHeadroom is how close to the true-peak ceiling counts as "at the ceiling".
const peakLimitHeadroom = 0.5

// peakLimited reports a clip that is below the target but already peaks at the
// ceiling. loudnorm cannot raise it without hitting the limit, so a re-encode
// lands at the same loudness and only costs quality. Without this check such
// clips would be re-encoded on every -apply run.
func peakLimited(lufs, truePeak float64, o options) bool {
	return lufs < o.target && truePeak >= o.truePeak-peakLimitHeadroom
}

// probeAudio returns nil when the file has no audio stream.
func probeAudio(ctx context.Context, path string) (*audioInfo, error) {
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error",
		"-select_streams", "a:0",
		"-show_entries", "stream=codec_name,sample_rate,channels,bit_rate",
		"-of", "json", path).Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe: %w", exitDetail(err))
	}
	return parseProbe(out)
}

func parseProbe(raw []byte) (*audioInfo, error) {
	var doc struct {
		Streams []audioInfo `json:"streams"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("ffprobe json: %w", err)
	}
	if len(doc.Streams) == 0 {
		return nil, nil
	}
	return &doc.Streams[0], nil
}

func loudnormArgs(o options) string {
	return fmt.Sprintf("loudnorm=I=%g:TP=%g:LRA=%g", o.target, o.truePeak, o.lra)
}

func measure(ctx context.Context, path string, o options) (measurement, error) {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-nostats", "-i", path,
		"-map", "0:a:0", "-af", loudnormArgs(o)+":print_format=json", "-f", "null", "-")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return measurement{}, fmt.Errorf("ffmpeg measure: %w: %s", err, lastLine(stderr.String()))
	}
	return parseMeasurement(stderr.String())
}

// parseMeasurement reads the last JSON object loudnorm prints to stderr.
func parseMeasurement(stderr string) (measurement, error) {
	end := strings.LastIndex(stderr, "}")
	start := strings.LastIndex(stderr[:max(end, 0)], "{")
	if start < 0 || end < start {
		return measurement{}, errors.New("loudnorm printed no measurement")
	}
	var m measurement
	if err := json.Unmarshal([]byte(stderr[start:end+1]), &m); err != nil {
		return measurement{}, fmt.Errorf("loudnorm json: %w", err)
	}
	if m.InputI == "" {
		return measurement{}, errors.New("loudnorm measurement has no input_i")
	}
	return m, nil
}

// encoderSet is the audio encoders the local ffmpeg build offers.
// A nil set means unknown, and every encoder is assumed present.
type encoderSet map[string]bool

func (e encoderSet) has(name string) bool {
	return e == nil || e[name]
}

// listEncoders asks ffmpeg which encoders it was built with.
func listEncoders(ctx context.Context) (encoderSet, error) {
	out, err := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-encoders").Output()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg -encoders: %w", exitDetail(err))
	}
	return parseEncoders(string(out)), nil
}

// parseEncoders reads lines such as " A....D libopus  libopus Opus".
func parseEncoders(out string) encoderSet {
	set := encoderSet{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && len(f[0]) == 6 && f[0][0] == 'A' {
			set[f[1]] = true
		}
	}
	return set
}

// audioEncoder picks an encoder that matches the source codec so the
// container (same extension) still accepts the stream. When the local
// ffmpeg lacks that encoder, it falls back to one the container accepts.
func audioEncoder(info audioInfo, ext string, enc encoderSet) ([]string, error) {
	mp3 := []string{"-c:a", "libmp3lame", "-q:a", "2"}
	aac := []string{"-c:a", "aac", "-b:a", bitrate(info, "192k")}
	opus := []string{"-c:a", "libopus", "-b:a", bitrate(info, "160k")}
	vorbis := []string{"-c:a", "libvorbis", "-q:a", "6"}

	var candidates [][]string
	switch c := info.Codec; {
	case c == "mp3":
		candidates = [][]string{mp3}
	case c == "aac":
		candidates = [][]string{aac, {"-c:a", "aac_at", "-b:a", bitrate(info, "192k")}}
	case c == "opus":
		candidates = [][]string{opus}
	case c == "vorbis":
		// Homebrew ffmpeg has no libvorbis; Opus fits webm, ogg, and mkv too.
		candidates = [][]string{vorbis, opus}
	case c == "flac":
		candidates = [][]string{{"-c:a", "flac"}}
	case strings.HasPrefix(c, "pcm_"):
		candidates = [][]string{{"-c:a", c}}
	}
	switch strings.ToLower(ext) {
	case ".webm", ".ogg", ".oga", ".opus", ".mkv":
		candidates = append(candidates, opus, vorbis)
	case ".wav":
		candidates = append(candidates, []string{"-c:a", "pcm_s16le"})
	case ".mp3":
		candidates = append(candidates, mp3)
	default:
		candidates = append(candidates, aac)
	}
	for _, c := range candidates {
		if enc.has(c[1]) {
			return c, nil
		}
	}
	return nil, fmt.Errorf("no audio encoder in this ffmpeg for %s (%s)", info.Codec, ext)
}

// bitrate keeps the source bit rate when known, never below 96k.
func bitrate(info audioInfo, fallback string) string {
	n, err := strconv.Atoi(info.BitRate)
	if err != nil || n <= 0 {
		return fallback
	}
	return strconv.Itoa(max(n, 96000))
}

// encode writes a loudness-corrected copy of src next to dst and returns
// the temp path. dst decides the container, so the file name never changes.
func encode(ctx context.Context, src, dst string, info *audioInfo, m measurement, o options) (string, error) {
	filter := fmt.Sprintf("%s:measured_I=%s:measured_TP=%s:measured_LRA=%s:measured_thresh=%s:offset=%s:linear=true",
		loudnormArgs(o), m.InputI, m.InputTP, m.InputLRA, m.InputThresh, m.TargetOffset)
	ext := filepath.Ext(dst)
	tmp := filepath.Join(filepath.Dir(dst), ".loudnorm-tmp-"+filepath.Base(dst))
	args := []string{"-hide_banner", "-nostats", "-loglevel", "error", "-y", "-i", src,
		"-map", "0:v?", "-map", "0:a:0", "-map_metadata", "0",
		"-c:v", "copy", "-af", filter}
	// loudnorm upsamples to 192 kHz; go back to the source rate.
	if info.SampleRate != "" && info.SampleRate != "0" {
		args = append(args, "-ar", info.SampleRate)
	}
	encArgs, err := audioEncoder(*info, ext, o.encoders)
	if err != nil {
		return "", err
	}
	args = append(args, encArgs...)
	if strings.EqualFold(ext, ".mp4") || strings.EqualFold(ext, ".m4a") || strings.EqualFold(ext, ".mov") {
		args = append(args, "-movflags", "+faststart")
	}
	args = append(args, tmp)

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("ffmpeg encode: %w: %s", err, lastLine(stderr.String()))
	}
	return tmp, nil
}

func exitDetail(err error) error {
	var ee *exec.ExitError
	if errors.As(err, &ee) && len(ee.Stderr) > 0 {
		return fmt.Errorf("%w: %s", err, lastLine(string(ee.Stderr)))
	}
	return err
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "\n"); i >= 0 {
		return s[i+1:]
	}
	return s
}
