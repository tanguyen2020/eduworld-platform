#!/usr/bin/env bash
# Unattended LightmapGI bake of zone scenes (WORLD_RENDERING §7). Godot 4.7 bakes lightmaps only in the editor, so this
# starts the editor (with a window — not headless) once with tools/world/lightmap_bake enabled, bakes every scene given
# and quits. One Godot process at a time. The first editor start of a checkout also builds the script documentation
# cache (several minutes on a dev machine): let it run.
#   GODOT=<path to Godot 4.7 editor> bash src/game/tools/world/bake_lightmaps.sh [res://…/Zone.tscn …]
# Default scenes: the zones whose static sun shadows are baked (main_hub, social_zone). BAKE_LOG=<file> keeps the full
# editor output.
set -euo pipefail
GAME_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GODOT="${GODOT:-godot}"
SCENES=("$@")
if [ ${#SCENES[@]} -eq 0 ]; then
  SCENES=(res://scenes/world/zones/main_hub/Zone.tscn res://scenes/world/zones/social_zone/Zone.tscn)
fi
PROJECT="$GAME_DIR/project.godot"
PLUGIN="res://tools/world/lightmap_bake/plugin.cfg"
# The editor ignores override.cfg, so the plugin is added to project.godot for this run only; the editor also rewrites
# project.godot when it quits (drops its comments and default-valued keys): the file is put back byte for byte.
PROJECT_BAK="$(mktemp)"
LOG="${BAKE_LOG:-$(mktemp)}"
cp "$PROJECT" "$PROJECT_BAK"
# Own editor settings for this run (the developer's are left alone): the window is not focused during an unattended
# run, and an editor that does not import or sleeps 100 ms per frame while unfocused never reaches the bake.
SETTINGS_HOME="$(mktemp -d)"
mkdir -p "$SETTINGS_HOME/Godot"
cat > "$SETTINGS_HOME/Godot/editor_settings-4.7.tres" <<'TRES'
[gd_resource type="EditorSettings" format=3]

[resource]
interface/editor/behavior/import_resources_when_unfocused = true
interface/editor/timers/unfocused_low_processor_mode_sleep_usec = 0
interface/editor/timers/low_processor_mode_sleep_usec = 0
TRES
cleanup() {
  cp "$PROJECT_BAK" "$PROJECT"
  rm -f "$PROJECT_BAK"
  if [ -z "${BAKE_LOG:-}" ]; then rm -f "$LOG"; fi
}
trap cleanup EXIT
if ! grep -q '^enabled=PackedStringArray(' "$PROJECT"; then
  echo "bake_lightmaps: no [editor_plugins] enabled= line in $PROJECT" >&2
  exit 2
fi
sed -i "s|^enabled=PackedStringArray(\(.*\))\$|enabled=PackedStringArray(\1, \"$PLUGIN\")|" "$PROJECT"
LIST="$(IFS=,; echo "${SCENES[*]}")"
CONFIG_DIR="$SETTINGS_HOME"
if command -v cygpath >/dev/null 2>&1; then CONFIG_DIR="$(cygpath -w "$SETTINGS_HOME")"; fi
APPDATA="$CONFIG_DIR" XDG_CONFIG_HOME="$SETTINGS_HOME" "$GODOT" -e --path "$GAME_DIR" -- "--bake-lightmaps=$LIST" >"$LOG" 2>&1 || true
grep "lightmap_bake:" "$LOG" || true
if ! grep -q "lightmap_bake: done, 0 failed" "$LOG"; then
  exit 1
fi
