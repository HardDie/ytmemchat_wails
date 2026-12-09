package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/HardDie/ytmemchat_wails/internal/alerts"
)

func TestParseMeasurement(t *testing.T) {
	stderr := `Input #0, mp3, from 'a.mp3':
[Parsed_loudnorm_0 @ 0x1]
{
	"input_i" : "-23.40",
	"input_tp" : "-4.10",
	"input_lra" : "2.00",
	"input_thresh" : "-33.50",
	"output_i" : "-16.00",
	"target_offset" : "0.10"
}
`
	m, err := parseMeasurement(stderr)
	if err != nil {
		t.Fatal(err)
	}
	want := measurement{InputI: "-23.40", InputTP: "-4.10", InputLRA: "2.00", InputThresh: "-33.50", TargetOffset: "0.10"}
	if m != want {
		t.Fatalf("got %+v want %+v", m, want)
	}
	if _, err := parseMeasurement("no json here"); err == nil {
		t.Fatal("want error without JSON")
	}
}

func TestParseProbe(t *testing.T) {
	info, err := parseProbe([]byte(`{"streams":[{"codec_name":"opus","sample_rate":"48000","channels":2}]}`))
	if err != nil || info == nil || info.Codec != "opus" || info.SampleRate != "48000" {
		t.Fatalf("got %+v, %v", info, err)
	}
	info, err = parseProbe([]byte(`{"streams":[]}`))
	if err != nil || info != nil {
		t.Fatalf("silent file: got %+v, %v", info, err)
	}
}

func TestAudioEncoder(t *testing.T) {
	brew := encoderSet{"aac": true, "libmp3lame": true, "libopus": true, "flac": true}
	cases := []struct {
		info audioInfo
		ext  string
		enc  encoderSet
		want string
	}{
		{audioInfo{Codec: "mp3"}, ".mp3", nil, "libmp3lame"},
		{audioInfo{Codec: "aac"}, ".mp4", nil, "aac"},
		{audioInfo{Codec: "opus"}, ".webm", nil, "libopus"},
		{audioInfo{Codec: "vorbis"}, ".ogg", nil, "libvorbis"},
		{audioInfo{Codec: "vorbis"}, ".webm", brew, "libopus"},
		{audioInfo{Codec: "aac"}, ".mp4", encoderSet{"aac_at": true}, "aac_at"},
		{audioInfo{Codec: "pcm_s24le"}, ".wav", nil, "pcm_s24le"},
		{audioInfo{Codec: "weird"}, ".webm", nil, "libopus"},
		{audioInfo{Codec: "weird"}, ".mov", nil, "aac"},
	}
	for _, c := range cases {
		got, err := audioEncoder(c.info, c.ext, c.enc)
		if err != nil || got[1] != c.want {
			t.Errorf("%s %s: got %v, %v want %s", c.info.Codec, c.ext, got, err, c.want)
		}
	}
	if _, err := audioEncoder(audioInfo{Codec: "vorbis"}, ".webm", encoderSet{"aac": true}); err == nil {
		t.Error("want error when no fitting encoder exists")
	}
}

func TestParseEncoders(t *testing.T) {
	out := `Encoders:
 V..... = Video
 ------
 V....D libx264              libx264 H.264
 A....D aac                  AAC (Advanced Audio Coding)
 A....D libopus              libopus Opus (codec opus)
`
	set := parseEncoders(out)
	if !set.has("aac") || !set.has("libopus") || set.has("libx264") || set.has("libvorbis") {
		t.Fatalf("got %v", set)
	}
}

func TestBitrate(t *testing.T) {
	if got := bitrate(audioInfo{BitRate: "64000"}, "160k"); got != "96000" {
		t.Errorf("low bit rate: got %s", got)
	}
	if got := bitrate(audioInfo{BitRate: "256000"}, "160k"); got != "256000" {
		t.Errorf("high bit rate: got %s", got)
	}
	if got := bitrate(audioInfo{}, "160k"); got != "160k" {
		t.Errorf("unknown bit rate: got %s", got)
	}
}

func TestWithinTarget(t *testing.T) {
	o := options{target: -16, truePeak: -1.5, tolerance: 1}
	if !withinTarget(-16.4, -3, o) {
		t.Error("close clip should be within target")
	}
	if withinTarget(-20, -3, o) {
		t.Error("quiet clip should not be within target")
	}
	if withinTarget(-16, 0, o) {
		t.Error("clipping peak should not be within target")
	}
}

func TestSelectFilesFromCommands(t *testing.T) {
	doc := alerts.File{Commands: []alerts.Command{
		{Name: "a", File: "a.mp3"},
		{Name: "b", File: " clips/b.webm "},
		{Name: "c", File: "a.mp3"},
	}}
	got, err := selectFiles(options{media: t.TempDir()}, doc, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a.mp3", "clips/b.webm"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestSelectFilesArgs(t *testing.T) {
	media := t.TempDir()
	if err := os.MkdirAll(filepath.Join(media, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	abs := filepath.Join(media, "sub", "x.mp4")
	o := options{media: media, files: []string{"new.mp3", abs}}
	got, err := selectFiles(o, alerts.File{}, os.ErrNotExist)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"new.mp3", "sub/x.mp4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}

	o.files = []string{filepath.Join(filepath.Dir(media), "outside.mp3")}
	if _, err := selectFiles(o, alerts.File{}, nil); err == nil {
		t.Fatal("want error for a file outside the media folder")
	}
	if _, err := selectFiles(options{media: media}, alerts.File{}, os.ErrNotExist); err == nil {
		t.Fatal("want error with no args and no commands file")
	}
}

func TestResetVolumes(t *testing.T) {
	v := 0.3
	doc := alerts.File{Commands: []alerts.Command{
		{Name: "a", File: "a.mp3", Volume: &v},
		{Name: "b", File: "b.mp3", Volume: &v},
	}}
	if n := resetVolumes(&doc, map[string]bool{"a.mp3": true}); n != 1 {
		t.Fatalf("cleared %d", n)
	}
	if doc.Commands[0].Volume != nil || doc.Commands[1].Volume == nil {
		t.Fatalf("got %+v", doc.Commands)
	}
}

func TestParseFlags(t *testing.T) {
	o, err := parseFlags([]string{"-media", "/m", "a.mp3"})
	if err != nil {
		t.Fatal(err)
	}
	if o.commands != filepath.Join("/m", "commands.yaml") || o.backup != filepath.Join("/m", ".loudnorm-backup") {
		t.Fatalf("defaults: %+v", o)
	}
	if !reflect.DeepEqual(o.files, []string{"a.mp3"}) {
		t.Fatalf("files: %v", o.files)
	}
	if _, err := parseFlags([]string{"-media", "/m", "-reset-volume"}); err == nil {
		t.Fatal("-reset-volume without -apply should fail")
	}
	if _, err := parseFlags([]string{"-media", "/m", "-target", "5"}); err == nil {
		t.Fatal("positive target should fail")
	}
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	cases := map[string]string{
		"~":        home,
		"~/alerts": filepath.Join(home, "alerts"),
		"/abs/x":   "/abs/x",
		"rel/x":    "rel/x",
		"~other/x": "~other/x",
	}
	for in, want := range cases {
		if got := expandHome(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestPeakLimited(t *testing.T) {
	o := options{target: -16, truePeak: -1.5}
	cases := []struct {
		name     string
		lufs, tp float64
		want     bool
	}{
		{"quiet, peak at ceiling", -17.8, -1.6, true},
		{"quiet, peak above ceiling", -17.2, -1.4, true},
		{"quiet, headroom left", -23, -10, false},
		{"loud, peak at ceiling", -10, -1.5, false},
	}
	for _, c := range cases {
		if got := peakLimited(c.lufs, c.tp, o); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestPlanSource(t *testing.T) {
	media := t.TempDir()
	backupDir := filepath.Join(media, ".loudnorm-backup")
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	clip := filepath.Join(media, "a.webm")
	backup := filepath.Join(backupDir, "a.webm")

	man, err := loadManifest(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	o := options{media: media, backup: backupDir, manifest: man}

	// First run: no record, no backup.
	write(clip, "original")
	p, err := planSource(o, "a.webm", clip)
	if err != nil || p.fromBackup || !p.refreshBackup || p.src != clip {
		t.Fatalf("first run: %+v, %v", p, err)
	}

	// After our own write: encode from the backup.
	write(backup, "original")
	write(clip, "output")
	if err := man.record("a.webm", clip); err != nil {
		t.Fatal(err)
	}
	reloaded, err := loadManifest(backupDir)
	if err != nil || reloaded.Outputs["a.webm"] != man.Outputs["a.webm"] {
		t.Fatalf("manifest not saved: %+v, %v", reloaded, err)
	}
	p, err = planSource(o, "a.webm", clip)
	if err != nil || !p.fromBackup || p.refreshBackup || p.src != backup {
		t.Fatalf("own output: %+v, %v", p, err)
	}

	// The user dropped in a new clip with the same name: it is the new original.
	write(clip, "new clip")
	p, err = planSource(o, "a.webm", clip)
	if err != nil || p.fromBackup || !p.refreshBackup || p.src != clip {
		t.Fatalf("replaced clip: %+v, %v", p, err)
	}

	// A backup from an older run without a record is never overwritten.
	write(filepath.Join(media, "b.webm"), "current")
	write(filepath.Join(backupDir, "b.webm"), "old original")
	p, err = planSource(o, "b.webm", filepath.Join(media, "b.webm"))
	if err != nil || p.fromBackup || p.refreshBackup {
		t.Fatalf("legacy backup: %+v, %v", p, err)
	}
}
