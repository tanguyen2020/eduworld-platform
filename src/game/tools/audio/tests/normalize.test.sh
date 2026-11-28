#!/bin/sh
# SPDX-License-Identifier: MIT
# normalize.test.sh (F137 T021, F137-AC-15, TC-UI-017): normalize.sh is reproducible and hits the loudness targets.
# Needs ffmpeg/ffprobe (run inside the audio-tools image: `make godot-audio-lint`). The sources are generated here
# (sine/noise from ffmpeg lavfi — first-party test doubles, MIT), never downloaded.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
N="$here/../normalize.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0
check() { if [ "$1" = "$2" ]; then echo "ok - $3"; else echo "not ok - $3 (got '$1', want '$2')"; fail=1; fi; }
field() { printf '%s' "$1" | sed -n "s/.*\"$2\":\([^,}]*\).*/\1/p" | tr -d '"'; }
within() { awk -v v="$1" -v t="$2" -v d="$3" 'BEGIN { print (v - t <= d && t - v <= d) ? "yes" : "no" }'; }

# Sources: a short UI blip with leading/trailing silence, and a 12 s stereo "music" bed (two sines + soft noise).
ffmpeg -nostdin -loglevel error -y -f lavfi -i "sine=frequency=660:duration=0.25" -af "adelay=150,apad=pad_dur=0.2,volume=-6dB" -ac 1 "$work/blip.wav"
ffmpeg -nostdin -loglevel error -y -f lavfi -i "sine=frequency=220:duration=12" -f lavfi -i "anoisesrc=d=12:c=pink:a=0.02:seed=7" \
  -filter_complex "[0:a][1:a]amix=inputs=2:normalize=0,volume=-14dB[a]" -map "[a]" -ac 2 "$work/bed.wav"

a=$(sh "$N" --kind=ui --in="$work/blip.wav" --out="$work/ui_a.ogg")
b=$(sh "$N" --kind=ui --in="$work/blip.wav" --out="$work/ui_b.ogg")
check "$(field "$a" sha256)" "$(field "$b" sha256)" "ui: same source twice → same sha256"
check "$(field "$a" channels)" "1" "ui: mono"
check "$(within "$(field "$a" loudness_lufs)" -18 1)" "yes" "ui: loudness within -18 ±1 LUFS ($(field "$a" loudness_lufs))"
check "$(awk -v t="$(field "$a" true_peak_dbtp)" 'BEGIN { print (t <= -1) ? "yes" : "no" }')" "yes" "ui: true peak ≤ -1 dBTP"
check "$(awk -v d="$(field "$a" duration_s)" 'BEGIN { print (d < 0.3) ? "yes" : "no" }')" "yes" "ui: leading/trailing silence trimmed ($(field "$a" duration_s) s)"

m=$(sh "$N" --kind=music --in="$work/bed.wav" --out="$work/m_a.ogg" --duration=8 --loop-crossfade=2)
n=$(sh "$N" --kind=music --in="$work/bed.wav" --out="$work/m_b.ogg" --duration=8 --loop-crossfade=2)
check "$(field "$m" sha256)" "$(field "$n" sha256)" "music: same source twice → same sha256"
check "$(field "$m" channels)" "2" "music: stereo"
check "$(within "$(field "$m" loudness_lufs)" -20 1)" "yes" "music: loudness within -20 ±1 LUFS ($(field "$m" loudness_lufs))"
check "$(within "$(field "$m" duration_s)" 8 0.05)" "yes" "music: loop of the requested length ($(field "$m" duration_s) s)"
codec=$(ffprobe -v error -select_streams a:0 -show_entries stream=codec_name -of csv=p=0 "$work/m_a.ogg")
check "$codec" "vorbis" "music: Ogg Vorbis"

x=$(sh "$N" --kind=ambience --in="$work/bed.wav" --out="$work/amb.ogg")
check "$(within "$(field "$x" loudness_lufs)" -26 1)" "yes" "ambience: loudness within -26 ±1 LUFS ($(field "$x" loudness_lufs))"

if sh "$N" --kind=nope --in="$work/bed.wav" --out="$work/x.ogg" 2>/dev/null; then check 0 2 "unknown kind is a usage error"; else echo "ok - unknown kind is a usage error"; fi
[ "$fail" = 0 ] && echo "normalize.test.sh: all passed" || { echo "normalize.test.sh: FAILED"; exit 1; }
