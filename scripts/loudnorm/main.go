// Command loudnorm evens out the loudness of alert media files.
//
// It measures each clip with the ffmpeg EBU R128 loudnorm filter.
// By default it only prints a report. With -apply it re-encodes each clip
// in place to the target loudness, keeping the same file name, so
// commands.yaml keeps working. Originals are copied to a backup folder first.
//
// Video streams are copied as is. Only the audio track is re-encoded.
// Files without audio (images, silent GIFs) are skipped.
//
// Usage:
//
//	go run ./scripts/loudnorm -media ~/alerts                 # report every command clip
//	go run ./scripts/loudnorm -media ~/alerts -apply          # normalize every command clip
//	go run ./scripts/loudnorm -media ~/alerts -apply new.mp4  # normalize only new clips
//
// ffmpeg and ffprobe must be on PATH.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"golang.org/x/text/unicode/norm"

	"github.com/HardDie/ytmemchat_wails/internal/alerts"
)

type options struct {
	media       string
	commands    string
	target      float64
	truePeak    float64
	lra         float64
	tolerance   float64
	apply       bool
	force       bool
	backup      string
	resetVolume bool
	files       []string
	encoders    encoderSet
	manifest    *manifest
}

func main() {
	opts, err := parseFlags(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "loudnorm:", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, opts, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "loudnorm:", err)
		os.Exit(1)
	}
}

func parseFlags(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("loudnorm", flag.ContinueOnError)
	fs.StringVar(&o.media, "media", "", "alert media folder (required)")
	fs.StringVar(&o.commands, "commands", "", "commands.yaml path (default <media>/commands.yaml)")
	fs.Float64Var(&o.target, "target", -16, "target integrated loudness, LUFS")
	fs.Float64Var(&o.truePeak, "tp", -1.5, "max true peak, dBTP")
	fs.Float64Var(&o.lra, "lra", 11, "target loudness range, LU")
	fs.Float64Var(&o.tolerance, "tolerance", 1, "skip clips already within this many LU of the target")
	fs.BoolVar(&o.apply, "apply", false, "re-encode clips (default is a dry-run report)")
	fs.BoolVar(&o.force, "force", false, "re-encode even clips already within tolerance")
	fs.StringVar(&o.backup, "backup", "", "folder for originals (default <media>/.loudnorm-backup)")
	fs.BoolVar(&o.resetVolume, "reset-volume", false, "with -apply, drop the volume field of commands whose clip was normalized")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: go run ./scripts/loudnorm -media DIR [flags] [file ...]\n\n")
		fmt.Fprintf(fs.Output(), "Without file arguments, every clip referenced by commands.yaml is processed.\n")
		fmt.Fprintf(fs.Output(), "File arguments are relative to -media or absolute.\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	o.files = fs.Args()
	for _, p := range []*string{&o.media, &o.commands, &o.backup} {
		*p = expandHome(*p)
	}
	for i := range o.files {
		o.files[i] = expandHome(o.files[i])
	}
	if strings.TrimSpace(o.media) == "" {
		fs.Usage()
		return o, errors.New("-media is required")
	}
	o.media = filepath.Clean(o.media)
	if o.commands == "" {
		o.commands = filepath.Join(o.media, "commands.yaml")
	}
	if o.backup == "" {
		o.backup = filepath.Join(o.media, ".loudnorm-backup")
	}
	if o.target > 0 || o.truePeak > 0 {
		return o, errors.New("-target and -tp must be negative")
	}
	if o.resetVolume && !o.apply {
		return o, errors.New("-reset-volume needs -apply")
	}
	return o, nil
}

func run(ctx context.Context, o options, out io.Writer) error {
	for _, bin := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(bin); err != nil {
			return fmt.Errorf("%s not found on PATH", bin)
		}
	}

	if o.apply {
		enc, err := listEncoders(ctx)
		if err != nil {
			return err
		}
		o.encoders = enc
		man, err := loadManifest(o.backup)
		if err != nil {
			return err
		}
		o.manifest = man
	}

	doc, docErr := alerts.LoadFile(o.commands)
	files, err := selectFiles(o, doc, docErr)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		fmt.Fprintln(out, "no clips to process")
		return nil
	}

	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "FILE\tLUFS\tTRUE PEAK\tGAIN\tRESULT")
	normalized := map[string]bool{}
	failed := 0
	for _, rel := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		res := processFile(ctx, o, rel)
		if res.err != nil {
			failed++
		}
		if res.changed {
			normalized[rel] = true
		}
		// macOS file names are NFD; compose them so the columns line up.
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", norm.NFC.String(rel), res.lufs, res.peak, res.gain, res.status())
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	if o.resetVolume && docErr == nil && len(normalized) > 0 {
		n := resetVolumes(&doc, normalized)
		if n > 0 {
			if err := alerts.SaveFile(o.commands, doc); err != nil {
				return err
			}
			fmt.Fprintf(out, "cleared volume on %d command(s) in %s\n", n, o.commands)
		}
	}
	if !o.apply {
		fmt.Fprintln(out, "dry run; pass -apply to re-encode")
	}
	if failed > 0 {
		return fmt.Errorf("%d clip(s) failed", failed)
	}
	return nil
}

// selectFiles returns media-relative, slash-separated paths, without duplicates.
func selectFiles(o options, doc alerts.File, docErr error) ([]string, error) {
	var raw []string
	if len(o.files) > 0 {
		for _, f := range o.files {
			rel, err := relToMedia(o.media, f)
			if err != nil {
				return nil, err
			}
			raw = append(raw, rel)
		}
	} else {
		if docErr != nil {
			return nil, fmt.Errorf("pass clip files or a readable commands file: %w", docErr)
		}
		for _, c := range doc.Commands {
			raw = append(raw, filepath.ToSlash(strings.TrimSpace(c.File)))
		}
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, f := range raw {
		if f == "" || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	return out, nil
}

// expandHome turns a leading ~ into the home folder.
// cmd.exe and Windows PowerShell 5 pass ~ through unexpanded.
func expandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") && !strings.HasPrefix(p, `~\`) {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, p[1:])
}

func relToMedia(media, file string) (string, error) {
	abs := file
	if !filepath.IsAbs(abs) {
		if _, err := os.Stat(abs); err != nil {
			abs = filepath.Join(media, file)
		}
	}
	abs, err := filepath.Abs(abs)
	if err != nil {
		return "", err
	}
	mediaAbs, err := filepath.Abs(media)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(mediaAbs, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside the media folder %s", file, media)
	}
	return filepath.ToSlash(rel), nil
}

// resetVolumes clears Volume on commands whose file was normalized.
func resetVolumes(doc *alerts.File, normalized map[string]bool) int {
	n := 0
	for i := range doc.Commands {
		c := &doc.Commands[i]
		if c.Volume != nil && normalized[filepath.ToSlash(strings.TrimSpace(c.File))] {
			c.Volume = nil
			n++
		}
	}
	return n
}
