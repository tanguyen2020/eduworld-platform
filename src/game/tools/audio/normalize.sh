#!/bin/sh
# SPDX-License-Identifier: MIT
# normalize.sh (F137 T023, F137-AC-15; ADR-0106 §7; WORLD_RENDERING §8.4): reproducible loudness normalisation and
# Ogg Vorbis encoding of one game sound. Run it in the pinned ffmpeg image (tools/audio/Dockerfile) or any ffmpeg 6.1
# container started with --network none; never on files you have not checked (downloads are data, not code).
#
#   sh normalize.sh --kind=<music|ambience|sfx|ui|stinger> --in=<source> --out=<file.ogg>
#                   [--start=<s>] [--duration=<s>] [--loop-crossfade=<s>] [--fade-out=<s>] [--no-silence-trim]
#                   [--config=<CONFIG_DEFAULTS.md>]
#
# Steps: (1) cut [start, start+duration]; with --loop-crossfade the cut becomes a seamless loop (the `c` seconds after
# the end are cross-faded into the first `c` seconds, equal power); SFX/UI/stinger lose leading/trailing silence;
# optional fade-out; mono for sfx/ui/stinger, stereo for music/ambience, 44.1 kHz. (2) loudness to the target of the
# kind from `audio_loudness_targets` (CONFIG_DEFAULTS, R33): clips ≥ 3 s use ffmpeg loudnorm in two passes (measure →
# linear gain); shorter clips are measured looped to 3 s (EBU R128 needs 400 ms blocks — the same rule as
# lint_audio.mjs) and get a gain + limiter, then one correction pass. True peak stays ≤ the maximum minus a margin for
# the Vorbis encoder. (3) libvorbis: music/ambience `audio_music_bitrate` (96 kbps), sfx/ui/stinger mono q4;
# bit-exact Ogg (fixed serial, no encoder tag) so the same source always gives the same sha256.
# Prints one JSON line: {"out","kind","loudness_lufs","true_peak_dbtp","duration_s","channels","sample_rate","sha256"}.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
config="$here/../../../../docs/00-overview/CONFIG_DEFAULTS.md"
kind="" in="" out="" start="0" duration="" xfade="0" fadeout="0" strim=1
for a in "$@"; do
  case "$a" in
    --kind=*) kind=${a#*=} ;;
    --in=*) in=${a#*=} ;;
    --out=*) out=${a#*=} ;;
    --start=*) start=${a#*=} ;;
    --duration=*) duration=${a#*=} ;;
    --loop-crossfade=*) xfade=${a#*=} ;;
    --fade-out=*) fadeout=${a#*=} ;;
    --no-silence-trim) strim=0 ;;
    --config=*) config=${a#*=} ;;
    *) echo "normalize.sh: unknown argument $a" >&2; exit 2 ;;
  esac
done
[ -n "$kind" ] && [ -n "$in" ] && [ -n "$out" ] || { echo "normalize.sh: --kind, --in and --out are required" >&2; exit 2; }
[ -f "$in" ] || { echo "normalize.sh: $in not found" >&2; exit 2; }
[ -f "$config" ] || { echo "normalize.sh: $config not found (CONFIG_DEFAULTS)" >&2; exit 2; }

# --- targets from CONFIG_DEFAULTS (`audio_loudness_targets`, `audio_music_bitrate`)
minus=$(printf '\342\210\222') # U+2212 used in CONFIG_DEFAULTS
row() { grep -F "| \`$1\` |" "$config" | head -n 1 | sed "s/$minus/-/g"; }
loud_row=$(row audio_loudness_targets)
num_after() { printf '%s' "$loud_row" | sed -n "s/.*$1[^-0-9]*\(-\{0,1\}[0-9][0-9]*\([.,][0-9]*\)\{0,1\}\) *$2.*/\1/p" | tr ',' '.' | head -n 1; }
case "$kind" in
  music) target=$(num_after 'nhạc' 'LUFS') ;;
  ambience) target=$(num_after 'ambience' 'LUFS') ;;
  sfx|ui|stinger) target=$(num_after 'SFX\/UI\/stinger' 'LUFS') ;;
  *) echo "normalize.sh: unknown kind $kind" >&2; exit 2 ;;
esac
tp_max=$(num_after 'true peak' 'dBTP')
bitrate=$(row audio_music_bitrate | awk -F'|' '{print $3}' | sed 's/^ *\([0-9][0-9]*\).*/\1/')
[ -n "$target" ] && [ -n "$tp_max" ] && [ -n "$bitrate" ] || { echo "normalize.sh: cannot read the targets from $config" >&2; exit 2; }
tp_goal=$(awk -v t="$tp_max" 'BEGIN { printf "%.2f", t - 0.7 }')

case "$kind" in
  music|ambience) ch=2 ;;
  *) ch=1 ;;
esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
ff() { ffmpeg -nostdin -hide_banner -loglevel error -y "$@"; }
dur_of() { ffprobe -v error -show_entries format=duration -of csv=p=0 "$1"; }
fmt="-ac $ch -ar 44100 -c:a pcm_f32le"

# --- (1) cut / loop / trim / fade → $tmp/a.wav
if [ "$xfade" != "0" ]; then
  total=$(dur_of "$in")
  if [ -z "$duration" ]; then duration=$(awk -v t="$total" -v s="$start" -v c="$xfade" 'BEGIN { printf "%.3f", t - s - c }'); fi
  b=$(awk -v s="$start" -v d="$duration" 'BEGIN { printf "%.3f", s + d }')
  hc=$(awk -v s="$start" -v c="$xfade" 'BEGIN { printf "%.3f", s + c }')
  # Separate steps (one ffmpeg graph with asplit + amix + concat fails on ffmpeg 6.1): head fades in, the part after
  # the loop end fades out, both are mixed into the first `c` seconds, then the body follows.
  # Input seeking (-ss/-t before -i, accurate seek while transcoding) so long field recordings are not decoded
  # from the start for every piece.
  ff -ss "$start" -t "$xfade" -i "$in" -af "afade=t=in:d=$xfade:curve=qsin" $fmt "$tmp/h.wav"
  ff -ss "$b" -t "$xfade" -i "$in" -af "afade=t=out:d=$xfade:curve=qsin" $fmt "$tmp/t.wav"
  ff -ss "$hc" -t "$(awk -v b="$b" -v h="$hc" 'BEGIN { printf "%.3f", b - h }')" -i "$in" $fmt "$tmp/b.wav"
  ff -i "$tmp/h.wav" -i "$tmp/t.wav" -filter_complex "[0:a][1:a]amix=inputs=2:normalize=0:duration=first[x]" -map "[x]" $fmt "$tmp/x.wav"
  ff -i "$tmp/x.wav" -i "$tmp/b.wav" -filter_complex "[0:a][1:a]concat=n=2:v=0:a=1[o]" -map "[o]" $fmt "$tmp/a.wav"
else
  # Order: skip to --start, drop leading/trailing silence (sfx/ui/stinger), then keep --duration seconds.
  chain="aformat=sample_fmts=flt"
  [ "$start" != "0" ] && chain="$chain,atrim=start=$start,asetpts=N/SR/TB"
  if [ "$strim" = 1 ] && [ "$ch" = 1 ]; then
    chain="$chain,silenceremove=start_periods=1:start_threshold=-60dB:start_silence=0.002,areverse,silenceremove=start_periods=1:start_threshold=-60dB:start_silence=0.01,areverse,asetpts=N/SR/TB"
  fi
  [ -n "$duration" ] && chain="$chain,atrim=duration=$duration"
  ff -i "$in" -af "$chain" $fmt "$tmp/a.wav"
fi
if [ "$fadeout" != "0" ]; then
  d=$(dur_of "$tmp/a.wav")
  st=$(awk -v d="$d" -v f="$fadeout" 'BEGIN { printf "%.3f", d - f }')
  ff -i "$tmp/a.wav" -af "afade=t=out:st=$st:d=$fadeout" $fmt "$tmp/f.wav"
  mv "$tmp/f.wav" "$tmp/a.wav"
fi

# --- loudness measure (short clips looped to ≥ 3 s, like lint_audio.mjs)
measure() {
  d=$(dur_of "$1")
  loops=$(awk -v d="$d" 'BEGIN { if (d < 3 && d > 0) { n = int(3 / d); if (n * d < 3) n++; print n - 1 } else print 0 }')
  if [ "$loops" -gt 0 ]; then set -- -stream_loop "$loops" -i "$1"; else set -- -i "$1"; fi
  ffmpeg -nostdin -hide_banner -nostats "$@" -af ebur128=peak=true -f null - 2>&1 | sed -n '/Summary:/,$p' > "$tmp/m.txt"
  m_i=$(sed -n 's/^ *I: *\(-\{0,1\}[0-9.inf]*\) LUFS.*/\1/p' "$tmp/m.txt" | head -n 1)
  m_tp=$(sed -n '/True peak:/,$ s/^ *Peak: *\(-\{0,1\}[0-9.inf]*\) dBFS.*/\1/p' "$tmp/m.txt" | head -n 1)
  [ "$m_i" = "-inf" ] && m_i=-70
  [ "$m_tp" = "-inf" ] && m_tp=-70
  return 0
}

# --- (2) loudness
d=$(dur_of "$tmp/a.wav")
long=$(awk -v d="$d" 'BEGIN { print (d >= 3) ? 1 : 0 }')
if [ "$long" = 1 ]; then
  ffmpeg -nostdin -hide_banner -nostats -i "$tmp/a.wav" -af "loudnorm=I=$target:TP=$tp_goal:LRA=20:print_format=json" -f null - 2>"$tmp/p1.txt"
  j() { sed -n "s/.*\"$1\" *: *\"\([^\"]*\)\".*/\1/p" "$tmp/p1.txt" | head -n 1; }
  ff -i "$tmp/a.wav" -af "loudnorm=I=$target:TP=$tp_goal:LRA=20:measured_I=$(j input_i):measured_TP=$(j input_tp):measured_LRA=$(j input_lra):measured_thresh=$(j input_thresh):offset=$(j target_offset):linear=true,aresample=44100" $fmt "$tmp/n.wav"
else
  limit=$(awk -v t="$tp_goal" 'BEGIN { printf "%.4f", 10 ^ ((t - 0.5) / 20) }')
  cp "$tmp/a.wav" "$tmp/n.wav"
  # Pass 1 sets the gain; the limiter lowers the crest of peaky clips, so up to 11 correction passes converge on the
  # target (stop when within 0.2 LU).
  for pass in 1 2 3 4 5 6 7 8 9 10 11 12; do
    measure "$tmp/n.wav"
    gain=$(awk -v t="$target" -v i="$m_i" 'BEGIN { printf "%.3f", t - i }')
    ok=$(awk -v g="$gain" 'BEGIN { print (g < 0.2 && g > -0.2) ? 1 : 0 }')
    [ "$ok" = 1 ] && break
    ff -i "$tmp/n.wav" -af "volume=${gain}dB,alimiter=limit=$limit:attack=1:release=30:level=0:latency=1" $fmt "$tmp/g.wav"
    mv "$tmp/g.wav" "$tmp/n.wav"
  done
fi

# --- (3) encode (bit-exact Ogg Vorbis)
mkdir -p "$(dirname "$out")"
if [ "$ch" = 2 ]; then enc="-b:a ${bitrate}k"; else enc="-q:a 4"; fi
ff -fflags +bitexact -i "$tmp/n.wav" -map_metadata -1 -map 0:a -c:a libvorbis $enc -ac "$ch" -ar 44100 \
  -flags:a +bitexact -fflags +bitexact "$out"

measure "$out"
sr=$(ffprobe -v error -select_streams a:0 -show_entries stream=sample_rate -of csv=p=0 "$out")
dur=$(ffprobe -v error -show_entries format=duration -of csv=p=0 "$out")
sha=$(sha256sum "$out" | cut -d' ' -f1)
printf '{"out":"%s","kind":"%s","loudness_lufs":%s,"true_peak_dbtp":%s,"duration_s":%s,"channels":%s,"sample_rate":%s,"sha256":"%s"}\n' \
  "$out" "$kind" "$m_i" "$m_tp" "$(awk -v d="$dur" 'BEGIN { printf "%.3f", d }')" "$ch" "$sr" "$sha"
