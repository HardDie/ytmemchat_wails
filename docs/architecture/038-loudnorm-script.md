# 38. Loudness normalization script for alert clips

* **Status:** Accepted
* **Date:** 2026-12-09
* **Authors:** @HardDie

---

## Context

1. Alert clips come from many sources.
2. Some are much louder than others.
3. The per-command `volume` is an HTML media gain from 0 to 1.
4. It can only make a clip quieter, never louder.
5. Matching clips by ear against voice and gameplay is slow.
6. We want a helper first, without new UI.

## Considered options

1. **Re-encode clips to one loudness target (EBU R128)**
   1. Won. Quiet clips can be raised as well as lowered.
   2. File names stay the same, so `commands.yaml` keeps working.
2. **Write a computed `volume` into `commands.yaml`**
   1. Lost. Gain is capped at 1, so quiet clips stay quiet.
   2. It would also overwrite volumes the streamer tuned by hand.
3. **Normalize in the overlay with Web Audio**
   1. Lost. Needs a loudness pass in the browser on every play.
   2. Changes OBS page behavior for every user.
4. **Button in the Commands pane**
   1. Lost for now. We want to try the workflow before adding UI.

## Decision

Use option 1 as a Go script in `scripts/loudnorm`.

1. Run with `go run ./scripts/loudnorm -media <folder>`.
2. It needs `ffmpeg` and `ffprobe` on `PATH`.
3. Default is a dry-run report of LUFS, true peak, and gain.
4. `-apply` re-encodes with two-pass `loudnorm` (`linear=true`).
5. Defaults: `-16` LUFS, `-1.5` dBTP true peak, `11` LU range.
6. Clips within `-tolerance` (1 LU) of the target are skipped.
7. Without file arguments it takes every file from `commands.yaml`.
8. File arguments limit the run to new clips.
9. Video streams are copied. Only the first audio track is re-encoded.
10. The audio encoder follows the source codec, so the extension stays valid.
11. The source sample rate is kept.
12. Files without audio are skipped.
13. Originals go to `<media>/.loudnorm-backup/` before the first change.
14. `-reset-volume` clears `volume` on commands whose clip changed.
15. The script imports `internal/alerts` and does not touch the app runtime.
16. It reads `ffmpeg -encoders` and falls back when an encoder is missing.
    1. Homebrew ffmpeg has no `libvorbis`.
    2. Vorbis audio in `.webm` then becomes Opus.
17. Each lossy encode loses a little more, so the script encodes from the original.
    1. `.loudnorm-backup/manifest.json` keeps the SHA-256 of each file it wrote.
    2. Clip hash matches the record: encode from the backup.
    3. Clip hash differs: it is a new clip, and it replaces the backup.
    4. No record and a backup exists (older run): keep the backup, encode the clip.
    5. A clip is never more than one encode away from its source.

## Consequences

### Positive

1. All clips start at the same loudness.
2. The `volume` field becomes a taste setting, not a fix.
3. No change to OBS pages, the WS contract, or the window.

### Negative and risks

1. Re-encoding lossy audio loses a little quality.
2. Users need ffmpeg installed.
3. Very short clips measure less reliably.
4. `-reset-volume` rewrites `commands.yaml` and drops YAML comments.
5. Clips with high peaks may stop short of the target.
   1. The true-peak limit wins over loudness.
   2. A clip below the target whose peak is within 0.5 dB of the limit is skipped.
   3. Without that skip, every `-apply` re-encoded it with no gain.

### Neutral

1. A Commands pane button may reuse this logic later.
2. Exports only include files named in `commands.yaml`, so the backup folder is not exported.
