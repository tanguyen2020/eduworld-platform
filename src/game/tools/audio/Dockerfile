# eduworld/audio-tools (F137 T003; ADR-0106 §7; WORLD_RENDERING §8.4): pinned ffmpeg for tools/audio/normalize.sh and
# the loudness re-measure of lint_audio.mjs (--measure), plus Node for the lint. Same Alpine 3.22.8 digest and ffmpeg
# 6.1.2 as the media-tools stage of deploy/docker/worker.Dockerfile, so normalisation and CI measure match bit for bit.
#   docker build -t eduworld/audio-tools:local -f src/game/tools/audio/Dockerfile src/game/tools/audio
#   docker run --rm --network none -v "$PWD:/repo:ro" -w /repo eduworld/audio-tools:local \
#     node src/game/tools/audio/lint_audio.mjs --measure --budget
# Run with --network none; downloaded sounds are data, the image never executes anything from them.
FROM alpine:3.22.8@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN apk add --no-cache 'ffmpeg=6.1.2-r2' 'nodejs~22' && addgroup -S -g 10001 app && adduser -S -D -H -u 10001 -G app app
LABEL org.opencontainers.image.title="eduworld/audio-tools"
USER 10001:10001
