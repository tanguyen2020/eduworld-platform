// Formats: Godot 4 text resources (format=3) written directly from resolved tokens (F005).
// Clarification 2026-11-19: the pipeline writes the .tres text itself instead of a Godot headless
// script, so `make design-tokens` / `-check` run identically without Godot. The first line is a `;`
// comment (VariantParser comment syntax) carrying the GENERATED marker.
import path from 'node:path';
import * as fontkit from 'fontkit';
import { GENERATED_MARK, GODOT_FONTS, OUTPUTS } from '../../style-dictionary.config.mjs';
import { DESIGN_DIR } from '../../lib/tokens.mjs';
import { godotColor } from '../../lib/color.mjs';
import { gdFloat, px } from '../../lib/names.mjs';
import { resPath } from './gdscript-tokens.mjs';

const iconRes = (name) => resPath(`${OUTPUTS.godotIconsDir}/${name}.svg`);

const mark = (what, version) => `; ${GENERATED_MARK}. ${what} (tokens@${version}). Run make design-tokens.`;

function resource(type, subs, ext, props, comment) {
  const loadSteps = subs.length + ext.length + 1;
  const steps = loadSteps > 1 ? ` load_steps=${loadSteps}` : '';
  const lines = [comment, `[gd_resource type="${type}"${steps} format=3]`, ''];
  for (const e of ext) lines.push(`[ext_resource type="${e.type}" path="${e.path}" id="${e.id}"]`);
  if (ext.length) lines.push('');
  for (const s of subs) {
    lines.push(`[sub_resource type="${s.type}" id="${s.id}"]`);
    for (const [k, v] of s.props) lines.push(`${k} = ${v}`);
    lines.push('');
  }
  lines.push('[resource]');
  for (const [k, v] of props) lines.push(`${k} = ${v}`);
  return lines.join('\n') + '\n';
}

/**
 * StyleBoxFlat. `bg` omitted → `draw_center = false` (outline only: focus ring, flat buttons). `shadow` adds a
 * soft drop shadow (cards); `expand` draws the box that far outside the control (focus ring with a gap).
 * `borderBottom` thickens the bottom edge (F097 answer tiles: candy depth); `padL` widens the left content margin
 * (room for the number badge of an answer tile); `padT` a tall top margin (picture tiles: picture above the label).
 * F114 cartoon outline: `padB` a bottom margin of its own (room for the hard bottom edge), `sides` border widths per
 * side (tab column: right border only), `expandTop` a negative value draws the box lower than the control — the face
 * of a pressed control sinks while the control keeps its height. `corners` sets a radius per corner (`top_left`…), e.g. the
 * square left corners of the chat quote strip whose accent bar would otherwise bend like a "(" (F112 chat polish).
 */
function styleBox(id, { bg, border, borderWidth = 0, borderBottom, sides, radius = 0, corners, padH = 0, padV = 0, padL, padT, padB, shadow, shadowSize = 0, expand = 0, expandTop }) {
  const props = [
    ['content_margin_left', gdFloat(padL ?? padH)],
    ['content_margin_top', gdFloat(padT ?? padV)],
    ['content_margin_right', gdFloat(padH)],
    ['content_margin_bottom', gdFloat(padB ?? padV)],
  ];
  if (bg === undefined) props.push(['draw_center', 'false']);
  else props.push(['bg_color', godotColor(bg)]);
  if (sides) {
    for (const side of ['left', 'top', 'right', 'bottom']) if (sides[side] > 0) props.push([`border_width_${side}`, String(sides[side])]);
    props.push(['border_color', godotColor(border)]);
  } else if (borderWidth > 0) {
    for (const side of ['left', 'top', 'right', 'bottom']) props.push([`border_width_${side}`, String(side === 'bottom' && borderBottom !== undefined ? borderBottom : borderWidth)]);
    props.push(['border_color', godotColor(border)]);
  }
  for (const c of ['top_left', 'top_right', 'bottom_right', 'bottom_left']) props.push([`corner_radius_${c}`, String(corners?.[c] ?? radius)]);
  if (expand > 0) for (const side of ['left', 'top', 'right', 'bottom']) props.push([`expand_margin_${side}`, gdFloat(expand)]);
  if (expandTop !== undefined && expandTop !== 0) props.push(['expand_margin_top', gdFloat(expandTop)]);
  if (shadow !== undefined && shadowSize > 0) {
    props.push(['shadow_color', godotColor(shadow)], ['shadow_size', String(shadowSize)], ['shadow_offset', `Vector2(0, ${gdFloat(Math.round(shadowSize / 2))})`]);
  }
  return { type: 'StyleBoxFlat', id: `StyleBoxFlat_${id}`, props };
}

/** Game icons written by the pipeline (formatIcon) and referenced by the Theme (CheckBox boxes). */
export const THEME_ICONS = { checked: 'checkbox_on', unchecked: 'checkbox_off', sliderKnob: 'slider_knob', toggleOn: 'toggle_on', toggleOff: 'toggle_off' };

const sub = (id) => `SubResource("StyleBoxFlat_${id}")`;

/**
 * Line height Godot gives a single line of the body font at `size` px: ascent + descent of the font file, each
 * rounded up (FreeType metrics). Used so controls reach the band's minimum height exactly.
 */
export function bodyLineHeight(size, key = 'body') {
  const font = fontkit.openSync(path.join(DESIGN_DIR, GODOT_FONTS[key].file));
  return Math.ceil((font.ascent * size) / font.unitsPerEm) + Math.ceil((-font.descent * size) / font.unitsPerEm);
}

/** Font files copied into the Godot project: {key → {res, file}}. */
export function godotFontFiles() {
  return Object.fromEntries(Object.entries(GODOT_FONTS).map(([k, f]) => {
    const name = f.file.split('/').pop();
    return [k, { src: f.file, dest: `${OUTPUTS.godotFontsDir}/${name}`, res: resPath(`${OUTPUTS.godotFontsDir}/${name}`) }];
  }));
}

/** Density leaves that compact mode floors (F125, DESIGN_SYSTEM §5.2): `density.compact.<leaf>`. */
export const COMPACT_FLOORS = ['font.small', 'button.min_height'];

/**
 * The resolved game context of `band` in compact mode (a phone, F125): every leaf of COMPACT_FLOORS becomes
 * max(band, compact) — never smaller than the band — so the compact Theme of a band only grows its smallest font and
 * its touch target (button, field and checkbox padding follow `button.min_height`).
 */
export function compactMap(map, band) {
  const out = new Map(map);
  for (const leaf of COMPACT_FLOORS) {
    const bandPath = `density.${band}.${leaf}`;
    const floorPath = `density.compact.${leaf}`;
    if (!map.has(bandPath) || !map.has(floorPath)) throw new Error(`compact theme needs ${bandPath} and ${floorPath}`);
    if (px(map.get(floorPath).value) > px(map.get(bandPath).value)) out.set(bandPath, { ...map.get(bandPath), value: map.get(floorPath).value });
  }
  return out;
}

/**
 * Theme for one density band. `map` is a resolved game context (normal or high contrast).
 * Button and field vertical padding reaches the minimum height: (min_height − body line height) / 2, rounded up.
 */
export function formatTheme(map, band, version, label) {
  const v = (p) => {
    if (!map.has(p)) throw new Error(`theme needs token ${p}`);
    return map.get(p).value;
  };
  const n = (p) => Math.round(px(v(p)));
  const font = n(`density.${band}.font.base`);
  const heading = n(`density.${band}.font.heading`);
  const small = n(`density.${band}.font.small`);
  const minH = n(`density.${band}.button.min_height`);
  const space = n(`density.${band}.spacing.base`);
  const padV = Math.max(Math.ceil((minH - bodyLineHeight(font)) / 2), 4);
  const icon = n('component.icon.size');
  const box = n('component.icon.checkbox_size');
  // Square icon-only buttons and checkbox rows reach the band's minimum touch target (DESIGN_SYSTEM §5.2).
  const padIcon = Math.max(Math.round((minH - icon) / 2), 4);
  const padBox = Math.max(Math.round((minH - box) / 2), 4);
  const space4 = n('size.space.4');
  const halfSpace = Math.round(space / 2);
  // Gap between the groups of a form (label + field, button, checkbox…): ¾ of the band spacing keeps a full S01
  // card with an error message inside a 720 px tall window.
  const formGap = Math.round(space * 0.75);
  const btnRadius = n('component.button.primary.radius');
  const border = n('component.button.border_width');
  const focusW = n('component.focus_ring.width');
  const fonts = godotFontFiles();
  const ext = [
    { type: 'FontFile', path: fonts.body.res, id: '1_body' },
    { type: 'FontFile', path: fonts.bodyBold.res, id: '2_body_bold' },
    { type: 'FontFile', path: fonts.heading.res, id: '3_heading' },
    { type: 'Texture2D', path: iconRes(THEME_ICONS.checked), id: '4_checkbox_on' },
    { type: 'Texture2D', path: iconRes(THEME_ICONS.unchecked), id: '5_checkbox_off' },
    { type: 'Texture2D', path: iconRes(THEME_ICONS.sliderKnob), id: '6_slider_knob' },
    { type: 'Texture2D', path: iconRes(THEME_ICONS.toggleOn), id: '7_toggle_on' },
    { type: 'Texture2D', path: iconRes(THEME_ICONS.toggleOff), id: '8_toggle_off' },
  ];
  const btn = { radius: btnRadius, padH: space, padV };
  // F114 tiered cartoon outline (DESIGN_SYSTEM §5.1, §5.2): one ink colour; tier 1 (interactive controls, window
  // frames) = outline + hard bottom edge, tier 2 (information surfaces) = thin outline only, tier 3 (stem, question
  // card, answer tiles, TextButton) unchanged.
  const ink = v('color.outline');
  const o = n(`density.${band}.outline.interactive`);
  const oi = n(`density.${band}.outline.info`);
  const d = n(`density.${band}.depth.rest`);
  const dp = n(`density.${band}.depth.pressed`);
  const sink = d - dp;
  const lineH = bodyLineHeight(font);
  /**
   * Rest and pressed geometry of a tier 1 control whose content line is `inner` px tall: the content stays centred
   * on the face above the bottom edge and the control keeps the band's minimum height; pressed, the edge shrinks to
   * `depth.pressed`, the face is drawn `sink` px lower and the content moves down by the same amount.
   */
  const raised = (base, inner, minTop = 4) => {
    const room = Math.max(minH - inner, 2 * minTop + d);
    const top = Math.max(Math.floor((room - d) / 2), minTop);
    const bottom = Math.max(room - top, top + d);
    return {
      rest: { ...base, border: ink, borderWidth: o, borderBottom: o + d, padT: top, padB: bottom },
      pressed: { ...base, border: ink, borderWidth: o, borderBottom: o + dp, padT: top + sink, padB: bottom - sink, expandTop: -sink },
    };
  };
  const tb = raised(btn, lineH);
  const ctb = raised({ ...btn, padH: halfSpace }, lineH);
  const iconLine = Math.max(icon, lineH);
  const ib = raised({ radius: btnRadius, padH: padIcon }, iconLine);
  const cb = raised({ radius: btnRadius, padH: space }, iconLine);
  const message = { radius: btnRadius, borderWidth: oi, padH: space, padV: halfSpace };
  // F097 activity player: answer tiles (6 colour sets), question card, drop zones, soft verdict panels.
  const stem = n(`density.${band}.font.stem`);
  const tileH = n(`density.${band}.answer.min_height`);
  const tileR = n('component.answer_tile.radius');
  const edge = n('component.answer_tile.edge');
  const badge = n('component.answer_tile.badge_size');
  const tilePadV = Math.max(Math.ceil((tileH - Math.min(bodyLineHeight(stem), bodyLineHeight(stem, 'bodyBold'))) / 2), 4);
  const resultW = n('component.answer_tile.result_border');
  // Tag pinned on a tile (F098): a pill of the band's small font, half the band spacing around the words.
  const tag = { radius: tileR, padH: halfSpace, padV: Math.round(space4 / 2) };
  const tile = { radius: tileR, borderWidth: border, borderBottom: edge, padH: space, padV: tilePadV, padL: space + badge + halfSpace };
  const zone = { radius: tileR, borderWidth: border, borderBottom: edge, padH: space, padV: tilePadV };
  const shadow = { shadow: v('component.form_card.shadow'), shadowSize: n('component.form_card.shadow_size') };
  // Picture tile (S02 presets): the picture fills the top margin (1.5 × the band's touch target), the label below.
  const picTop = Math.round(minH * 1.5) + halfSpace;
  const picture = { radius: btnRadius, padH: halfSpace, border: ink, borderWidth: o };
  const pictureRest = { ...picture, borderBottom: o + d, padT: picTop - d, padB: halfSpace + d };
  const picturePressed = { ...picture, borderBottom: o + dp, padT: picTop - d + sink, padB: halfSpace + d - sink, expandTop: -sink };
  // Window frames (panel, dialog, title bar): outline and bottom edge, never pressed.
  const frame = { border: ink, borderWidth: o, borderBottom: o + d };
  const titleBar = { ...frame, radius: btnRadius, padH: space, padT: halfSpace, padB: halfSpace + d };
  // Slider groove and filled part: outline + edge; the groove height comes from the content margins.
  const groove = { ...frame, radius: btnRadius, padH: 0, padT: halfSpace, padB: halfSpace + d };
  // F112 chat polish: the soft chat look (component.chat.*).
  const chatO = n('component.chat.bubble_outline');
  const bubbleShadow = { shadow: v('component.chat.bubble_shadow'), shadowSize: n('component.chat.bubble_shadow_size') };
  const bubble = { border: v('component.chat.bubble_border'), borderWidth: chatO, radius: tileR, padH: halfSpace + Math.round(space4 / 2), padV: Math.round(space4 * 1.5), ...bubbleShadow };
  const quoteR = Math.round(btnRadius / 2);
  const quote = { sides: { left: Math.max(oi, n('size.border.3')) }, corners: { top_left: 0, bottom_left: 0, top_right: quoteR, bottom_right: quoteR }, padH: halfSpace, padV: Math.round(space4 / 2) };
  const reaction = { border: v('component.chat.bubble_border'), borderWidth: chatO, radius: tileR, padH: Math.round(halfSpace / 2), padV: Math.round(space4 / 4) };
  const pill = { border: v('component.chat.bubble_border'), borderWidth: chatO, radius: tileR, padH: halfSpace + Math.round(space4 / 2), padV: space4 };
  const quick = { border: chatO > 0 ? v('component.chat.bubble_border') : v('component.chat.quick_border'), borderWidth: Math.max(chatO, n('size.border.1')), radius: tileR, padH: halfSpace + Math.round(space4 / 2), padV: space4 };
  const subs = [
    styleBox('button_normal', { ...tb.rest, bg: v('component.button.primary.bg') }),
    styleBox('button_hover', { ...tb.rest, bg: v('component.button.primary.bg_pressed') }),
    styleBox('button_pressed', { ...tb.pressed, bg: v('component.button.primary.bg_pressed') }),
    styleBox('button_disabled', { ...tb.rest, bg: v('component.progress.track') }),
    styleBox('secondary_normal', { ...tb.rest, bg: v('component.button.secondary.bg') }),
    styleBox('secondary_hover', { ...tb.rest, bg: v('component.button.secondary.bg_pressed') }),
    styleBox('secondary_pressed', { ...tb.pressed, bg: v('component.button.secondary.bg_pressed') }),
    styleBox('danger_normal', { ...tb.rest, bg: v('component.button.danger.bg') }),
    styleBox('danger_hover', { ...tb.rest, bg: v('component.button.danger.bg_pressed') }),
    styleBox('danger_pressed', { ...tb.pressed, bg: v('component.button.danger.bg_pressed') }),
    styleBox('hint_normal', { ...tb.rest, bg: v('component.hint_button.bg') }),
    styleBox('hint_pressed', { ...tb.pressed, bg: v('component.hint_button.bg') }),
    styleBox('panel', { ...frame, bg: v('component.panel.bg'), border: v('component.panel.border'), radius: n('component.panel.radius'), padH: n('component.panel.padding'), padV: n('component.panel.padding') }),
    styleBox('quest_card', { bg: v('component.quest_card.bg'), radius: n('component.quest_card.radius'), padH: space, padV: space }),
    styleBox('hud', { bg: v('component.hud.bg'), border: ink, borderWidth: oi, radius: btnRadius, padH: space, padV: Math.round(space / 2) }),
    styleBox('voice_caption', { bg: v('component.voice_caption.bg'), radius: btnRadius, padH: space, padV: Math.round(space / 2) }),
    styleBox('feedback_correct', { bg: v('component.feedback.correct_bg'), border: v('component.feedback.correct_border'), borderWidth: border, radius: btnRadius, padH: space, padV: Math.round(space / 2) }),
    styleBox('feedback_incorrect', { bg: v('component.feedback.try_bg'), border: v('component.feedback.try_border'), borderWidth: border, radius: btnRadius, padH: space, padV: Math.round(space / 2) }),
    ...[1, 2, 3, 4, 5, 6].flatMap((i) => [
      styleBox(`tile${i}_normal`, { ...tile, bg: v(`component.answer_tile.bg_${i}`), border: v(`component.answer_tile.accent_${i}`) }),
      styleBox(`tile${i}_hover`, { ...tile, borderWidth: border + 1, bg: v(`component.answer_tile.bg_${i}`), border: v(`component.answer_tile.accent_${i}`) }),
      styleBox(`tile${i}_pressed`, { ...tile, bg: v(`component.answer_tile.accent_${i}`), border: v('component.progress_trail.outline') }),
    ]),
    // F098 tap-to-answer: graded tiles (right / not yet right / right answer) and the tags pinned on them.
    styleBox('tile_correct', { ...tile, borderWidth: resultW, borderBottom: edge, bg: v('component.answer_tile.correct_bg'), border: v('component.answer_tile.correct_border') }),
    styleBox('tile_try', { ...tile, borderWidth: resultW, borderBottom: edge, bg: v('component.answer_tile.try_bg'), border: v('component.answer_tile.try_border') }),
    // F099: resting tile after grading (neither chosen nor the right answer), caption card, video screen.
    styleBox('tile_rest', { ...tile, bg: v('component.answer_tile.rest_bg'), border: v('component.answer_tile.rest_border') }),
    styleBox('caption_card', { bg: v('component.caption.bg'), border: v('component.caption.border'), borderWidth: border, radius: tileR, padH: space, padV: halfSpace }),
    styleBox('media_stage', { bg: v('component.media_stage.bg'), radius: tileR }),
    styleBox('tag_correct', { ...tag, bg: v('component.answer_tile.tag_correct_bg') }),
    styleBox('tag_try', { ...tag, bg: v('component.answer_tile.tag_try_bg') }),
    styleBox('tag_pending', { ...tag, borderWidth: border, bg: v('component.answer_tile.tag_pending_bg'), border: v('component.answer_tile.tag_pending_border') }),
    styleBox('picture_normal', { ...pictureRest, bg: v('component.choice_chip.bg') }),
    styleBox('picture_hover', { ...pictureRest, bg: v('component.button.secondary.bg_hover') }),
    styleBox('picture_selected', { ...picturePressed, bg: v('component.choice_chip.selected_bg') }),
    styleBox('question_card', { bg: v('component.question_card.bg'), border: v('component.question_card.border'), borderWidth: border, radius: tileR, padH: space, padV: space, ...shadow }),
    // F073 phone fix: the question card of a mini-game on the compact phone canvas — half the band spacing above and
    // below the stem, so two full rows of cards stay in view on a 740×360 phone.
    styleBox('question_card_compact', { bg: v('component.question_card.bg'), border: v('component.question_card.border'), borderWidth: border, radius: tileR, padH: space, padV: halfSpace, ...shadow }),
    // F073 phone fix: no frame, no margin (a MiniGameHost inside the ActivityHost board does not draw a second frame).
    styleBox('bare', {}),
    styleBox('drop_zone', { ...zone, bg: v('component.drop_zone.bg'), border: v('component.drop_zone.border') }),
    styleBox('drop_zone_hover', { ...zone, bg: v('component.drop_zone.bg_hover'), border: v('component.drop_zone.border') }),
    styleBox('drop_zone_pressed', { ...zone, bg: v('component.drop_zone.bg_hover'), border: v('color.accent.primary') }),
    styleBox('activity_board', { bg: v('component.activity_board.bg'), border: v('component.activity_board.border'), borderWidth: border, radius: n('component.panel.radius'), padH: space, padV: space, ...shadow }),
    styleBox('progress_bg', { bg: v('component.progress.track'), border: ink, borderWidth: oi, radius: btnRadius }),
    styleBox('progress_fill', { bg: v('component.progress.fill'), border: ink, borderWidth: oi, radius: btnRadius }),
    // Single-line fields are as tall as the band's minimum control height (S01: ≥ 48 px, g1_3 ≥ 64 px).
    styleBox('line_edit', { bg: v('color.surface.panel_alt'), border: v('component.button.secondary.border'), borderWidth: border, radius: btnRadius, padH: space, padV }),
    styleBox('line_edit_focus', { bg: v('color.surface.panel_alt'), border: v('component.focus_ring.color'), borderWidth: focusW, radius: btnRadius, padH: space, padV }),
    styleBox('line_edit_read_only', { bg: v('color.surface.panel_alt'), border: v('component.progress.track'), borderWidth: border, radius: btnRadius, padH: space, padV }),
    // Keyboard/gamepad focus: an outline drawn just outside the control (visible on filled and outlined buttons).
    styleBox('focus_ring', { border: v('component.focus_ring.color'), borderWidth: focusW, radius: btnRadius + focusW, expand: focusW + Math.round(space4 / 2) }),
    styleBox('icon_normal', { ...ib.rest, bg: v('component.button.secondary.bg') }),
    styleBox('icon_hover', { ...ib.rest, bg: v('component.button.secondary.bg_pressed') }),
    styleBox('icon_pressed', { ...ib.pressed, bg: v('component.button.secondary.bg_pressed') }),
    // F114: a chosen chip is pressed in (yellow, sunk face, short edge) with a tick; not chosen = white, raised.
    styleBox('chip_normal', { ...cb.rest, bg: v('component.choice_chip.bg') }),
    styleBox('chip_hover', { ...cb.rest, bg: v('component.button.secondary.bg_hover') }),
    styleBox('chip_selected', { ...cb.pressed, bg: v('component.choice_chip.selected_bg') }),
    styleBox('text_normal', { ...btn }),
    styleBox('text_hover', { ...btn, bg: v('component.button.secondary.bg_hover') }),
    styleBox('text_pressed', { ...btn, bg: v('component.button.secondary.bg_pressed') }),
    styleBox('checkbox', { radius: btnRadius, padH: space4, padV: padBox }),
    styleBox('checkbox_hover', { radius: btnRadius, padH: space4, padV: padBox, bg: v('component.button.secondary.bg_hover') }),
    styleBox('inline_error', { ...message, bg: v('component.inline_error.bg'), border: v('component.inline_error.border') }),
    styleBox('info_banner', { ...message, bg: v('component.info_banner.bg'), border: v('component.info_banner.border') }),
    styleBox('form_card', { ...frame, bg: v('component.form_card.bg'), border: v('component.form_card.border'), radius: n('component.panel.radius'), padH: n('component.form_card.padding'), padV: n('component.form_card.padding') }),
    styleBox('speech_bubble', { bg: v('component.speech_bubble.bg'), border: v('component.speech_bubble.border'), borderWidth: oi, radius: n('component.panel.radius'), padH: space, padV: space }),
    // F114 new variants: HUD chip (tier 2 button), section tag, value chip, scrims, title bars, tab column, tabs, slider.
    styleBox('hud_chip', { ...btn, bg: v('component.button.secondary.bg'), border: ink, borderWidth: oi }),
    styleBox('hud_chip_hover', { ...btn, bg: v('component.button.secondary.bg_pressed'), border: ink, borderWidth: oi }),
    styleBox('section_tag', { bg: v('component.section_tag.bg'), border: v('component.section_tag.border'), borderWidth: oi, radius: tileR, padH: space, padV: space4 }),
    // F123: unread count pill (HUD bell) and "Mới" tag of an unread inbox row — tier 2, thin ink outline.
    styleBox('count_badge', { bg: v('component.count_badge.bg'), border: v('component.count_badge.border'), borderWidth: oi, radius: tileR, padH: halfSpace, padV: Math.round(space4 / 2) }),
    // F102: party member card (tier 2, thin ink outline), its faded state while the member reconnects, warning banner.
    // F125: white tile holding the icon of a window title bar (any icon colour reads on the blue bar), tier 2.
    styleBox('title_icon_badge', { bg: v('component.party_card.bg'), border: ink, borderWidth: oi, radius: btnRadius, padH: Math.round(space4 / 2), padV: Math.round(space4 / 2) }),
    styleBox('party_card', { bg: v('component.party_card.bg'), border: v('component.party_card.border'), borderWidth: oi, radius: tileR, padH: halfSpace, padV: halfSpace }),
    styleBox('party_card_away', { bg: v('component.party_card.away_bg'), border: v('component.party_card.away_border'), borderWidth: oi, radius: tileR, padH: halfSpace, padV: halfSpace }),
    styleBox('warning_banner', { ...message, bg: v('component.warning_banner.bg'), border: v('component.warning_banner.border') }),
    // F119: chat panel, bubbles (tier 2, thin ink outline), reply / quote box (accent bar on the left), reaction pills.
    // F119 + F112 chat polish (2026-11-29): soft chat — no ink outline (high contrast puts a 3 px one back through
    // component.chat.bubble_outline), soft shadow under the bubbles, bubbles sized to their words, brand-blue own bubble,
    // quote strip with square left corners (a rounded left bar drew a stray "("), pills for tabs / quick replies / reactions.
    styleBox('chat_panel', { bg: v('component.chat.panel_bg'), border: v('component.chat.panel_border'), borderWidth: chatO, radius: tileR, padH: halfSpace, padV: halfSpace }),
    styleBox('chat_bubble_other', { ...bubble, bg: v('component.chat.bubble_other_bg') }),
    styleBox('chat_bubble_mine', { ...bubble, bg: v('component.chat.bubble_mine_bg') }),
    styleBox('chat_bubble_mention', { ...bubble, bg: v('component.chat.bubble_mention_bg') }),
    styleBox('chat_quote', { ...quote, bg: v('component.chat.quote_bg'), border: v('component.chat.quote_border') }),
    styleBox('chat_quote_mine', { ...quote, bg: v('component.chat.quote_mine_bg'), border: v('component.chat.quote_mine_border') }),
    styleBox('reaction_pill', { ...reaction, bg: v('component.chat.reaction_bg') }),
    styleBox('reaction_pill_mine', { ...reaction, bg: v('component.chat.reaction_mine_bg') }),
    styleBox('chat_pill', { ...pill, bg: v('component.chat.tab_bg') }),
    styleBox('chat_pill_hover', { ...pill, bg: v('component.chat.tab_hover_bg') }),
    styleBox('chat_pill_selected', { ...pill, bg: v('component.chat.tab_selected_bg') }),
    styleBox('chat_pill_bar', { ...pill, bg: v('component.chat.tab_bar_bg') }),
    styleBox('chat_pill_bar_selected', { ...pill, bg: v('component.chat.tab_bar_selected_bg') }),
    styleBox('chat_quick', { ...quick, bg: v('component.chat.quick_bg') }),
    styleBox('chat_quick_hover', { ...quick, bg: v('component.chat.quick_hover_bg') }),
    styleBox('chat_composer_bar', { ...quick, bg: v('component.chat.composer_bg'), padH: space4, padV: Math.round(space4 / 2) }),
    styleBox('chat_composer_bar_focus', { ...quick, bg: v('component.chat.composer_bg'), border: v('component.focus_ring.color'), borderWidth: focusW, padH: space4, padV: Math.round(space4 / 2) }),
    styleBox('chat_composer_input', { padH: halfSpace, padV }),
    styleBox('chat_send', { radius: tileR, padH: padIcon, padV: 0, bg: v('component.button.primary.bg') }),
    styleBox('chat_send_pressed', { radius: tileR, padH: padIcon, padV: 0, bg: v('component.button.primary.bg_pressed') }),
    styleBox('chat_send_disabled', { radius: tileR, padH: padIcon, padV: 0, bg: v('component.progress.track') }),
    styleBox('chat_flat_icon', { radius: tileR, padH: padIcon, padV: 0 }),
    styleBox('chat_flat_icon_hover', { radius: tileR, padH: padIcon, padV: 0, bg: v('component.chat.tab_hover_bg') }),
    styleBox('chat_unread', { bg: v('component.chat.unread_bg'), border: v('component.chat.bubble_border'), borderWidth: chatO, radius: tileR, padH: Math.max(Math.round(halfSpace / 2), space4), padV: 0 }),
    styleBox('chat_new_pill', { bg: v('component.chat.new_pill_bg'), border: v('component.chat.bubble_border'), borderWidth: chatO, radius: tileR, padH: space, padV: space4, ...bubbleShadow }),
    styleBox('value_chip', { bg: v('component.settings.value_bg'), border: ink, borderWidth: oi, radius: btnRadius, padH: halfSpace, padV: Math.round(space4 / 2) }),
    styleBox('scrim', { bg: v('color.overlay.scrim') }),
    styleBox('scrim_nested', { bg: v('color.overlay.scrim_nested') }),
    styleBox('title_bar', { ...titleBar, bg: v('component.settings.title_bg') }),
    styleBox('confirm_title_bar', { ...titleBar, bg: v('component.settings.confirm_title_bg') }),
    styleBox('tab_column', { bg: v('component.settings.tab_column_bg'), border: ink, sides: { right: o }, radius: btnRadius, padH: halfSpace, padV: halfSpace }),
    styleBox('tab_idle', { ...tb.rest, border: undefined, borderWidth: 0, borderBottom: undefined }),
    styleBox('tab_hover', { ...tb.rest, border: undefined, borderWidth: 0, borderBottom: undefined, bg: v('component.settings.tab_hover_bg') }),
    styleBox('tab_idle_pressed', { ...tb.pressed, border: undefined, borderWidth: 0, borderBottom: undefined, expandTop: undefined, bg: v('component.settings.tab_hover_bg') }),
    styleBox('tab_selected', { ...tb.rest, bg: v('component.settings.tab_selected_bg') }),
    styleBox('tab_selected_pressed', { ...tb.pressed, bg: v('component.settings.tab_selected_bg') }),
    // F119 "≥ 3 tin": the chat board tabs (Cảm xúc / Nhãn dán / Ảnh động) — the settings tab look with half the side padding so
    // the three icon + word chips stay on one line in a half-window chat column.
    styleBox('chat_tab_idle', { ...ctb.rest, border: undefined, borderWidth: 0, borderBottom: undefined }),
    styleBox('chat_tab_hover', { ...ctb.rest, border: undefined, borderWidth: 0, borderBottom: undefined, bg: v('component.settings.tab_hover_bg') }),
    styleBox('chat_tab_idle_pressed', { ...ctb.pressed, border: undefined, borderWidth: 0, borderBottom: undefined, expandTop: undefined, bg: v('component.settings.tab_hover_bg') }),
    styleBox('chat_tab_selected', { ...ctb.rest, bg: v('component.settings.tab_selected_bg') }),
    styleBox('chat_tab_selected_pressed', { ...ctb.pressed, bg: v('component.settings.tab_selected_bg') }),
    styleBox('slider', { ...groove, bg: v('component.slider.track') }),
    styleBox('slider_fill', { ...groove, bg: v('component.slider.fill') }),
  ];
  const c = (p) => godotColor(v(p));
  // Icons keep their own colours (white modulate) unless a variant tints a white icon (chosen chip tick, tabs).
  const white = godotColor(v('palette.white'));
  const iconColors = (type, idle, chosen = idle) => [
    [`${type}/colors/icon_disabled_color`, idle],
    [`${type}/colors/icon_focus_color`, idle],
    [`${type}/colors/icon_hover_color`, idle],
    [`${type}/colors/icon_hover_pressed_color`, chosen],
    [`${type}/colors/icon_normal_color`, idle],
    [`${type}/colors/icon_pressed_color`, chosen],
  ];
  const fontColors = (type, color, pressed = color) => [
    [`${type}/colors/font_color`, color],
    [`${type}/colors/font_disabled_color`, color],
    [`${type}/colors/font_focus_color`, color],
    [`${type}/colors/font_hover_color`, color],
    [`${type}/colors/font_hover_pressed_color`, pressed],
    [`${type}/colors/font_pressed_color`, pressed],
  ];
  // F112 chat polish: a soft chat button (pill / chip / round send): one style per state, bold words, icons keep their
  // own colours, the shared focus ring.
  const chatButton = (type, color, normal, hover, pressed, disabled = normal) => [
    [`${type}/base_type`, '&"Button"'],
    ...fontColors(type, color),
    ...iconColors(type, white),
    [`${type}/constants/h_separation`, String(Math.round(halfSpace / 2))],
    [`${type}/constants/icon_max_width`, String(icon)],
    [`${type}/fonts/font`, 'ExtResource("2_body_bold")'],
    [`${type}/styles/disabled`, sub(disabled)],
    [`${type}/styles/focus`, sub('focus_ring')],
    [`${type}/styles/hover`, sub(hover)],
    [`${type}/styles/hover_pressed`, sub(pressed)],
    [`${type}/styles/normal`, sub(normal)],
    [`${type}/styles/pressed`, sub(pressed)],
  ];
  const props = [
    ['default_font', 'ExtResource("1_body")'],
    ['default_font_size', String(font)],
    ['Button/colors/font_color', c('component.button.primary.text')],
    ['Button/colors/font_disabled_color', c('color.text.secondary')],
    ['Button/colors/font_focus_color', c('component.button.primary.text')],
    ['Button/colors/font_hover_color', c('component.button.primary.text')],
    ['Button/colors/font_pressed_color', c('component.button.primary.text')],
    // F135/F136 phone polish: a disabled primary button (light `button_disabled` background) tints its white icon like
    // its words, so "→ Tiếp" stays "→ Tiếp" instead of an empty icon slot pushing the words off centre. Variants that
    // keep their own look when disabled (tiles, HUD chips) keep their icons' own colours below.
    ['Button/colors/icon_disabled_color', c('color.text.secondary')],
    ['Button/constants/h_separation', String(halfSpace)],
    ['Button/constants/icon_max_width', String(icon)],
    ['Button/font_sizes/font_size', String(font)],
    ['Button/fonts/font', 'ExtResource("2_body_bold")'],
    ['Button/styles/disabled', sub('button_disabled')],
    ['Button/styles/focus', sub('focus_ring')],
    ['Button/styles/hover', sub('button_hover')],
    ['Button/styles/normal', sub('button_normal')],
    ['Button/styles/pressed', sub('button_pressed')],
    ['CheckBox/colors/font_color', c('color.text.primary')],
    ['CheckBox/colors/font_focus_color', c('color.text.primary')],
    ['CheckBox/colors/font_hover_color', c('color.text.primary')],
    ['CheckBox/colors/font_hover_pressed_color', c('color.text.primary')],
    ['CheckBox/colors/font_pressed_color', c('color.text.primary')],
    ['CheckBox/constants/h_separation', String(halfSpace)],
    ['CheckBox/icons/checked', 'ExtResource("4_checkbox_on")'],
    ['CheckBox/icons/unchecked', 'ExtResource("5_checkbox_off")'],
    ['CheckBox/styles/focus', sub('focus_ring')],
    ['CheckBox/styles/hover', sub('checkbox_hover')],
    ['CheckBox/styles/hover_pressed', sub('checkbox_hover')],
    ['CheckBox/styles/normal', sub('checkbox')],
    ['CheckBox/styles/pressed', sub('checkbox')],
    ['ChoiceChip/base_type', '&"Button"'],
    ['ChoiceChip/colors/font_color', c('component.choice_chip.text')],
    ['ChoiceChip/colors/font_focus_color', c('component.choice_chip.text')],
    ['ChoiceChip/colors/font_hover_color', c('component.choice_chip.text')],
    ['ChoiceChip/colors/font_hover_pressed_color', c('component.choice_chip.selected_text')],
    ['ChoiceChip/colors/font_pressed_color', c('component.choice_chip.selected_text')],
    ...iconColors('ChoiceChip', white, c('component.choice_chip.selected_text')),
    ['ChoiceChip/constants/h_separation', String(halfSpace)],
    ['ChoiceChip/constants/icon_max_width', String(icon)],
    ['ChoiceChip/styles/disabled', sub('chip_normal')],
    ['ChoiceChip/styles/focus', sub('focus_ring')],
    ['ChoiceChip/styles/hover', sub('chip_hover')],
    ['ChoiceChip/styles/hover_pressed', sub('chip_selected')],
    ['ChoiceChip/styles/normal', sub('chip_normal')],
    ['ChoiceChip/styles/pressed', sub('chip_selected')],
    ['ExamClockWarningLabel/base_type', '&"Label"'],
    ['ExamClockWarningLabel/colors/font_color', c('component.exam_clock.warning_text')],
    ['FeedbackCorrectPanel/base_type', '&"PanelContainer"'],
    ['FeedbackCorrectPanel/styles/panel', sub('feedback_correct')],
    ['FeedbackIncorrectPanel/base_type', '&"PanelContainer"'],
    ['FeedbackIncorrectPanel/styles/panel', sub('feedback_incorrect')],
    ['FeedbackLabel/base_type', '&"Label"'],
    ['FeedbackLabel/colors/font_color', c('component.feedback.text')],
    ['FeedbackLabel/fonts/font', 'ExtResource("3_heading")'],
    ...[1, 2, 3, 4, 5, 6].flatMap((i) => [
      [`AnswerTile${i}/base_type`, '&"Button"'],
      [`AnswerTile${i}/colors/font_color`, c('component.answer_tile.text')],
      [`AnswerTile${i}/colors/font_disabled_color`, c('component.answer_tile.text')],
      [`AnswerTile${i}/colors/font_focus_color`, c('component.answer_tile.text')],
      [`AnswerTile${i}/colors/font_hover_color`, c('component.answer_tile.text')],
      [`AnswerTile${i}/colors/font_hover_pressed_color`, c('component.answer_tile.text_selected')],
      [`AnswerTile${i}/colors/font_pressed_color`, c('component.answer_tile.text_selected')],
      [`AnswerTile${i}/colors/icon_disabled_color`, white],
      [`AnswerTile${i}/constants/h_separation`, String(halfSpace)],
      [`AnswerTile${i}/constants/icon_max_width`, String(icon)],
      [`AnswerTile${i}/font_sizes/font_size`, String(stem)],
      [`AnswerTile${i}/fonts/font`, 'ExtResource("2_body_bold")'],
      [`AnswerTile${i}/styles/disabled`, sub(`tile${i}_normal`)],
      [`AnswerTile${i}/styles/focus`, sub('focus_ring')],
      [`AnswerTile${i}/styles/hover`, sub(`tile${i}_hover`)],
      [`AnswerTile${i}/styles/hover_pressed`, sub(`tile${i}_pressed`)],
      [`AnswerTile${i}/styles/normal`, sub(`tile${i}_normal`)],
      [`AnswerTile${i}/styles/pressed`, sub(`tile${i}_pressed`)],
    ]),
    // F098: graded answer tiles and their tags (icon badge + words, never colour alone).
    ...[
      [`AnswerTileCorrect/base_type`, '&"Button"'],
      [`AnswerTileCorrect/colors/font_color`, c('component.answer_tile.text')],
      [`AnswerTileCorrect/colors/font_disabled_color`, c('component.answer_tile.text')],
      [`AnswerTileCorrect/colors/font_focus_color`, c('component.answer_tile.text')],
      [`AnswerTileCorrect/colors/font_hover_color`, c('component.answer_tile.text')],
      [`AnswerTileCorrect/colors/font_hover_pressed_color`, c('component.answer_tile.text')],
      [`AnswerTileCorrect/colors/font_pressed_color`, c('component.answer_tile.text')],
      [`AnswerTileCorrect/colors/icon_disabled_color`, white],
      [`AnswerTileCorrect/constants/h_separation`, String(halfSpace)],
      [`AnswerTileCorrect/constants/icon_max_width`, String(icon)],
      [`AnswerTileCorrect/font_sizes/font_size`, String(stem)],
      [`AnswerTileCorrect/fonts/font`, 'ExtResource("2_body_bold")'],
      [`AnswerTileCorrect/styles/disabled`, sub('tile_correct')],
      [`AnswerTileCorrect/styles/hover`, sub('tile_correct')],
      [`AnswerTileCorrect/styles/hover_pressed`, sub('tile_correct')],
      [`AnswerTileCorrect/styles/normal`, sub('tile_correct')],
      [`AnswerTileCorrect/styles/pressed`, sub('tile_correct')],
      [`AnswerTileCorrect/styles/focus`, sub('focus_ring')],
      [`AnswerTileTry/base_type`, '&"Button"'],
      [`AnswerTileTry/colors/font_color`, c('component.answer_tile.text')],
      [`AnswerTileTry/colors/font_disabled_color`, c('component.answer_tile.text')],
      [`AnswerTileTry/colors/font_focus_color`, c('component.answer_tile.text')],
      [`AnswerTileTry/colors/font_hover_color`, c('component.answer_tile.text')],
      [`AnswerTileTry/colors/font_hover_pressed_color`, c('component.answer_tile.text')],
      [`AnswerTileTry/colors/font_pressed_color`, c('component.answer_tile.text')],
      [`AnswerTileTry/colors/icon_disabled_color`, white],
      [`AnswerTileTry/constants/h_separation`, String(halfSpace)],
      [`AnswerTileTry/constants/icon_max_width`, String(icon)],
      [`AnswerTileTry/font_sizes/font_size`, String(stem)],
      [`AnswerTileTry/fonts/font`, 'ExtResource("2_body_bold")'],
      [`AnswerTileTry/styles/disabled`, sub('tile_try')],
      [`AnswerTileTry/styles/hover`, sub('tile_try')],
      [`AnswerTileTry/styles/hover_pressed`, sub('tile_try')],
      [`AnswerTileTry/styles/normal`, sub('tile_try')],
      [`AnswerTileTry/styles/pressed`, sub('tile_try')],
      [`AnswerTileTry/styles/focus`, sub('focus_ring')],
      [`AnswerTileRest/base_type`, '&"Button"'],
      [`AnswerTileRest/colors/font_color`, c('component.answer_tile.rest_text')],
      [`AnswerTileRest/colors/font_disabled_color`, c('component.answer_tile.rest_text')],
      [`AnswerTileRest/colors/font_focus_color`, c('component.answer_tile.rest_text')],
      [`AnswerTileRest/colors/font_hover_color`, c('component.answer_tile.rest_text')],
      [`AnswerTileRest/colors/font_hover_pressed_color`, c('component.answer_tile.rest_text')],
      [`AnswerTileRest/colors/font_pressed_color`, c('component.answer_tile.rest_text')],
      [`AnswerTileRest/colors/icon_disabled_color`, white],
      [`AnswerTileRest/constants/h_separation`, String(halfSpace)],
      [`AnswerTileRest/constants/icon_max_width`, String(icon)],
      [`AnswerTileRest/font_sizes/font_size`, String(stem)],
      [`AnswerTileRest/fonts/font`, 'ExtResource("2_body_bold")'],
      [`AnswerTileRest/styles/disabled`, sub('tile_rest')],
      [`AnswerTileRest/styles/hover`, sub('tile_rest')],
      [`AnswerTileRest/styles/hover_pressed`, sub('tile_rest')],
      [`AnswerTileRest/styles/normal`, sub('tile_rest')],
      [`AnswerTileRest/styles/pressed`, sub('tile_rest')],
      [`AnswerTileRest/styles/focus`, sub('focus_ring')],
      [`TileTagCorrect/base_type`, '&"Label"'],
      [`TileTagCorrect/colors/font_color`, c('component.answer_tile.tag_text')],
      [`TileTagCorrect/font_sizes/font_size`, String(small)],
      [`TileTagCorrect/fonts/font`, 'ExtResource("2_body_bold")'],
      [`TileTagCorrect/styles/normal`, sub('tag_correct')],
      [`TileTagTry/base_type`, '&"Label"'],
      [`TileTagTry/colors/font_color`, c('component.answer_tile.tag_text')],
      [`TileTagTry/font_sizes/font_size`, String(small)],
      [`TileTagTry/fonts/font`, 'ExtResource("2_body_bold")'],
      [`TileTagTry/styles/normal`, sub('tag_try')],
      [`TileTagPending/base_type`, '&"Label"'],
      [`TileTagPending/colors/font_color`, c('component.answer_tile.tag_pending_text')],
      [`TileTagPending/font_sizes/font_size`, String(small)],
      [`TileTagPending/fonts/font`, 'ExtResource("2_body_bold")'],
      [`TileTagPending/styles/normal`, sub('tag_pending')],
    ],
    ['ActivityBoard/base_type', '&"PanelContainer"'],
    ['AnswerBox/base_type', '&"VBoxContainer"'],
    ['AnswerBox/constants/separation', String(space)],
    // F073 phone fix: the rows of a mini-game question on the compact phone canvas (card, instruction, answers).
    ['AnswerBoxCompact/base_type', '&"VBoxContainer"'],
    ['AnswerBoxCompact/constants/separation', String(halfSpace)],
    ['AnswerFlow/base_type', '&"HFlowContainer"'],
    ['AnswerFlow/constants/h_separation', String(space)],
    ['AnswerFlow/constants/v_separation', String(space)],
    ['AnswerGrid/base_type', '&"GridContainer"'],
    ['AnswerGrid/constants/h_separation', String(space)],
    ['AnswerGrid/constants/v_separation', String(space)],
    // Phone fit (STUDENT_GAME_UX_LEARNING §3.3a, §4.3, review 2026-12-08): the grid of answer tiles of a compact question
    // and the weight tray of the balance under the question card (smallest phone) — half the band spacing between tiles.
    ['AnswerGridCompact/base_type', '&"GridContainer"'],
    ['AnswerGridCompact/constants/h_separation', String(halfSpace)],
    ['AnswerGridCompact/constants/v_separation', String(halfSpace)],
    ['AnswerFlowCompact/base_type', '&"HFlowContainer"'],
    ['AnswerFlowCompact/constants/h_separation', String(halfSpace)],
    ['AnswerFlowCompact/constants/v_separation', String(halfSpace)],
    ['ActivityBoard/styles/panel', sub('activity_board')],
    ['DropZone/base_type', '&"Button"'],
    ['DropZone/colors/font_color', c('component.question_card.text')],
    ['DropZone/colors/font_disabled_color', c('component.question_card.text')],
    ['DropZone/colors/font_focus_color', c('component.question_card.text')],
    ['DropZone/colors/font_hover_color', c('component.question_card.text')],
    ['DropZone/colors/font_hover_pressed_color', c('component.question_card.text')],
    ['DropZone/colors/font_pressed_color', c('component.question_card.text')],
    ['DropZone/colors/icon_disabled_color', white],
    ['DropZone/constants/h_separation', String(halfSpace)],
    ['DropZone/constants/icon_max_width', String(icon)],
    ['DropZone/font_sizes/font_size', String(stem)],
    ['DropZone/fonts/font', 'ExtResource("2_body_bold")'],
    ['DropZone/styles/disabled', sub('drop_zone')],
    ['DropZone/styles/focus', sub('focus_ring')],
    ['DropZone/styles/hover', sub('drop_zone_hover')],
    ['DropZone/styles/hover_pressed', sub('drop_zone_pressed')],
    ['DropZone/styles/normal', sub('drop_zone')],
    ['DropZone/styles/pressed', sub('drop_zone_pressed')],
    ['InstructionLabel/base_type', '&"Label"'],
    ['InstructionLabel/colors/font_color', c('component.text_button.text')],
    ['InstructionLabel/fonts/font', 'ExtResource("2_body_bold")'],
    ['PictureTile/base_type', '&"Button"'],
    ['PictureTile/colors/font_color', c('component.button.secondary.text')],
    ['PictureTile/colors/font_focus_color', c('component.button.secondary.text')],
    ['PictureTile/colors/font_hover_color', c('component.button.secondary.text')],
    ['PictureTile/colors/font_hover_pressed_color', c('component.choice_chip.selected_text')],
    ['PictureTile/colors/font_pressed_color', c('component.choice_chip.selected_text')],
    ['PictureTile/colors/icon_disabled_color', white],
    ['PictureTile/styles/disabled', sub('picture_normal')],
    ['PictureTile/styles/focus', sub('focus_ring')],
    ['PictureTile/styles/hover', sub('picture_hover')],
    ['PictureTile/styles/hover_pressed', sub('picture_selected')],
    ['PictureTile/styles/normal', sub('picture_normal')],
    ['PictureTile/styles/pressed', sub('picture_selected')],
    ['QuestionCard/base_type', '&"PanelContainer"'],
    ['QuestionCard/styles/panel', sub('question_card')],
    ['QuestionCardCompact/base_type', '&"PanelContainer"'],
    ['QuestionCardCompact/styles/panel', sub('question_card_compact')],
    ['StemLabel/base_type', '&"Label"'],
    ['StemLabel/colors/font_color', c('component.question_card.text')],
    ['StemLabel/font_sizes/font_size', String(stem)],
    ['StemLabel/fonts/font', 'ExtResource("3_heading")'],
    // Phone side layout of a widget question (balance_scale): the stem in a narrow column beside the widget, heading
    // font halfway between the band body and stem sizes (STUDENT_GAME_UX_LEARNING §4.3).
    ['StemLabelCompact/base_type', '&"Label"'],
    ['StemLabelCompact/colors/font_color', c('component.question_card.text')],
    ['StemLabelCompact/font_sizes/font_size', String(Math.round((font + stem) / 2))],
    ['StemLabelCompact/fonts/font', 'ExtResource("3_heading")'],
    // Smallest phone (640×360): the stem of a widget question in a full-width card over the balance, at most two lines —
    // heading font at the band body size (STUDENT_GAME_UX_LEARNING §4.3, review 2026-12-08).
    ['StemLabelPhone/base_type', '&"Label"'],
    ['StemLabelPhone/colors/font_color', c('component.question_card.text')],
    ['StemLabelPhone/font_sizes/font_size', String(font)],
    ['StemLabelPhone/fonts/font', 'ExtResource("3_heading")'],
    ['FieldBox/base_type', '&"VBoxContainer"'],
    ['FieldBox/constants/separation', String(space4)],
    ['FormBox/base_type', '&"VBoxContainer"'],
    ['FormBox/constants/separation', String(formGap)],
    ['FormCard/base_type', '&"PanelContainer"'],
    ['FormCard/styles/panel', sub('form_card')],
    ['HeadingLabel/base_type', '&"Label"'],
    ['HeadingLabel/colors/font_color', c('color.text.primary')],
    ['HeadingLabel/font_sizes/font_size', String(heading)],
    ['HeadingLabel/fonts/font', 'ExtResource("3_heading")'],
    ['HintButton/base_type', '&"Button"'],
    ['HintButton/colors/font_color', c('component.hint_button.text')],
    ['HintButton/colors/font_focus_color', c('component.hint_button.text')],
    ['HintButton/colors/font_hover_color', c('component.hint_button.text')],
    ['HintButton/colors/font_pressed_color', c('component.hint_button.text')],
    ['HintButton/styles/hover', sub('hint_normal')],
    ['HintButton/styles/normal', sub('hint_normal')],
    ['HintButton/styles/pressed', sub('hint_pressed')],
    ['HudLabel/base_type', '&"Label"'],
    ['HudLabel/colors/font_color', c('component.hud.text')],
    ['HudPanel/base_type', '&"PanelContainer"'],
    ['HudPanel/styles/panel', sub('hud')],
    // F073 phone fix: the items of a HUD bar (progress, points, clock) keep the full band spacing between them.
    ['HudBox/base_type', '&"HBoxContainer"'],
    ['HudBox/constants/separation', String(space)],
    ['IconButton/base_type', '&"Button"'],
    ['IconButton/colors/font_color', c('component.button.secondary.text')],
    ['IconButton/colors/font_hover_color', c('component.button.secondary.text')],
    ['IconButton/colors/font_pressed_color', c('component.button.secondary.text')],
    ['IconButton/constants/icon_max_width', String(icon)],
    ['IconButton/styles/disabled', sub('icon_normal')],
    ['IconButton/styles/focus', sub('focus_ring')],
    ['IconButton/styles/hover', sub('icon_hover')],
    ['IconButton/styles/hover_pressed', sub('icon_pressed')],
    ['IconButton/styles/normal', sub('icon_normal')],
    ['IconButton/styles/pressed', sub('icon_pressed')],
    ['InfoBannerLabel/base_type', '&"Label"'],
    ['InfoBannerLabel/colors/font_color', c('component.info_banner.text')],
    ['InfoBannerPanel/base_type', '&"PanelContainer"'],
    ['InfoBannerPanel/styles/panel', sub('info_banner')],
    ['InlineErrorLabel/base_type', '&"Label"'],
    ['InlineErrorLabel/colors/font_color', c('component.inline_error.text')],
    ['InlineErrorPanel/base_type', '&"PanelContainer"'],
    ['InlineErrorPanel/styles/panel', sub('inline_error')],
    ['Label/colors/font_color', c('color.text.primary')],
    ['Label/font_sizes/font_size', String(font)],
    ['LineEdit/colors/caret_color', c('color.text.primary')],
    ['LineEdit/colors/clear_button_color', c('color.text.secondary')],
    ['LineEdit/colors/clear_button_color_pressed', c('component.icon.primary')],
    ['LineEdit/colors/font_color', c('color.text.primary')],
    ['LineEdit/colors/font_placeholder_color', c('color.text.muted')],
    ['LineEdit/colors/font_uneditable_color', c('color.text.secondary')],
    ['LineEdit/font_sizes/font_size', String(font)],
    ['LineEdit/styles/focus', sub('line_edit_focus')],
    ['LineEdit/styles/normal', sub('line_edit')],
    ['LineEdit/styles/read_only', sub('line_edit_read_only')],
    // F119: the chat composer is a multi-line TextEdit — same field look as LineEdit (no engine default grey).
    ['TextEdit/colors/caret_color', c('color.text.primary')],
    ['TextEdit/colors/font_color', c('color.text.primary')],
    ['TextEdit/colors/font_placeholder_color', c('color.text.muted')],
    ['TextEdit/colors/font_readonly_color', c('color.text.secondary')],
    ['TextEdit/font_sizes/font_size', String(font)],
    ['TextEdit/styles/focus', sub('line_edit_focus')],
    ['TextEdit/styles/normal', sub('line_edit')],
    ['TextEdit/styles/read_only', sub('line_edit_read_only')],
    ['LogoLabel/base_type', '&"Label"'],
    ['LogoLabel/colors/font_color', c('component.logo.text')],
    ['LogoLabel/colors/font_outline_color', c('component.logo.outline')],
    ['LogoLabel/constants/outline_size', String(n('component.logo.outline_width'))],
    ['LogoLabel/font_sizes/font_size', String(n('component.logo.font_size'))],
    ['LogoLabel/fonts/font', 'ExtResource("3_heading")'],
    ['MutedLabel/base_type', '&"Label"'],
    ['MutedLabel/colors/font_color', c('color.text.muted')],
    ['Panel/styles/panel', sub('panel')],
    ['BarePanel/base_type', '&"PanelContainer"'],
    ['BarePanel/styles/panel', sub('bare')],
    ['PanelContainer/styles/panel', sub('panel')],
    ['ProgressBar/styles/background', sub('progress_bg')],
    ['ProgressBar/styles/fill', sub('progress_fill')],
    ['QuestCard/base_type', '&"PanelContainer"'],
    ['QuestCard/styles/panel', sub('quest_card')],
    ['RichTextLabel/colors/default_color', c('color.text.primary')],
    ['RichTextLabel/font_sizes/normal_font_size', String(font)],
    ['ScreenMargin/base_type', '&"MarginContainer"'],
    ['ScreenMargin/constants/margin_bottom', String(space)],
    ['ScreenMargin/constants/margin_left', String(space)],
    ['ScreenMargin/constants/margin_right', String(space)],
    ['ScreenMargin/constants/margin_top', String(space)],
    ['SecondaryButton/base_type', '&"Button"'],
    ['SecondaryButton/colors/font_color', c('component.button.secondary.text')],
    ['SecondaryButton/colors/font_focus_color', c('component.button.secondary.text')],
    ['SecondaryButton/colors/font_hover_color', c('component.button.secondary.text')],
    ['SecondaryButton/colors/font_pressed_color', c('component.button.secondary.text')],
    ['SecondaryButton/styles/disabled', sub('secondary_normal')],
    ['SecondaryButton/styles/hover', sub('secondary_hover')],
    ['SecondaryButton/styles/normal', sub('secondary_normal')],
    ['SecondaryButton/styles/pressed', sub('secondary_pressed')],
    ['SpeechBubble/base_type', '&"PanelContainer"'],
    ['SpeechBubble/styles/panel', sub('speech_bubble')],
    ['SpeechBubbleLabel/base_type', '&"Label"'],
    ['SpeechBubbleLabel/colors/font_color', c('component.speech_bubble.text')],
    ['TextButton/base_type', '&"Button"'],
    ['TextButton/colors/font_color', c('component.text_button.text')],
    ['TextButton/colors/font_focus_color', c('component.text_button.text')],
    ['TextButton/colors/font_hover_color', c('component.text_button.text')],
    ['TextButton/colors/font_hover_pressed_color', c('component.text_button.text')],
    ['TextButton/colors/font_pressed_color', c('component.text_button.text')],
    ['TextButton/constants/h_separation', String(halfSpace)],
    ['TextButton/constants/icon_max_width', String(icon)],
    ['TextButton/styles/focus', sub('focus_ring')],
    ['TextButton/styles/hover', sub('text_hover')],
    ['TextButton/styles/hover_pressed', sub('text_pressed')],
    ['TextButton/styles/normal', sub('text_normal')],
    ['TextButton/styles/pressed', sub('text_pressed')],
    ['ToolbarBox/base_type', '&"HBoxContainer"'],
    ['ToolbarBox/constants/separation', String(halfSpace)],
    // F099: readable caption card (stem size of the band) and the dark screen behind the video picture.
    ['CaptionCard/base_type', '&"PanelContainer"'],
    ['CaptionCard/styles/panel', sub('caption_card')],
    ['CaptionLabel/base_type', '&"Label"'],
    ['CaptionLabel/colors/font_color', c('component.caption.text')],
    ['CaptionLabel/font_sizes/font_size', String(stem)],
    ['CaptionLabel/fonts/font', 'ExtResource("2_body_bold")'],
    ['MediaStage/base_type', '&"PanelContainer"'],
    ['MediaStage/styles/panel', sub('media_stage')],
    // F114 (DESIGN_SYSTEM §5.1): danger button (leave / end only), HUD chip (tier 2 button), section tag, value chip,
    // scrims, window title bars, Settings tab column and tabs, toggle switch, slider.
    ['DangerButton/base_type', '&"Button"'],
    ...fontColors('DangerButton', c('component.button.danger.text')),
    ['DangerButton/styles/disabled', sub('danger_normal')],
    ['DangerButton/styles/focus', sub('focus_ring')],
    ['DangerButton/styles/hover', sub('danger_hover')],
    ['DangerButton/styles/hover_pressed', sub('danger_pressed')],
    ['DangerButton/styles/normal', sub('danger_normal')],
    ['DangerButton/styles/pressed', sub('danger_pressed')],
    ['HudChip/base_type', '&"Button"'],
    ...fontColors('HudChip', c('component.button.secondary.text')),
    ['HudChip/colors/icon_disabled_color', white],
    ['HudChip/styles/disabled', sub('hud_chip')],
    ['HudChip/styles/focus', sub('focus_ring')],
    ['HudChip/styles/hover', sub('hud_chip_hover')],
    ['HudChip/styles/hover_pressed', sub('hud_chip_hover')],
    ['HudChip/styles/normal', sub('hud_chip')],
    ['HudChip/styles/pressed', sub('hud_chip_hover')],
    ['SectionTag/base_type', '&"Label"'],
    ['SectionTag/colors/font_color', c('component.section_tag.text')],
    ['SectionTag/font_sizes/font_size', String(small)],
    ['SectionTag/fonts/font', 'ExtResource("2_body_bold")'],
    ['SectionTag/styles/normal', sub('section_tag')],
    ['CountBadge/base_type', '&"Label"'],
    ['CountBadge/colors/font_color', c('component.count_badge.text')],
    ['CountBadge/font_sizes/font_size', String(small)],
    ['CountBadge/fonts/font', 'ExtResource("2_body_bold")'],
    ['CountBadge/styles/normal', sub('count_badge')],
    ['TitleIconBadge/base_type', '&"PanelContainer"'],
    ['TitleIconBadge/styles/panel', sub('title_icon_badge')],
    ['PartyMemberCard/base_type', '&"PanelContainer"'],
    ['PartyMemberCard/styles/panel', sub('party_card')],
    ['PartyMemberCardAway/base_type', '&"PanelContainer"'],
    ['PartyMemberCardAway/styles/panel', sub('party_card_away')],
    ['PartyAwayLabel/base_type', '&"Label"'],
    ['PartyAwayLabel/colors/font_color', c('component.party_card.away_text')],
    ['WarningBannerPanel/base_type', '&"PanelContainer"'],
    ['WarningBannerPanel/styles/panel', sub('warning_banner')],
    ['WarningBannerLabel/base_type', '&"Label"'],
    ['WarningBannerLabel/colors/font_color', c('component.warning_banner.text')],
    ['ChatPanel/base_type', '&"PanelContainer"'],
    ['ChatPanel/styles/panel', sub('chat_panel')],
    ['ChatBubbleOther/base_type', '&"PanelContainer"'],
    ['ChatBubbleOther/styles/panel', sub('chat_bubble_other')],
    ['ChatBubbleMine/base_type', '&"PanelContainer"'],
    ['ChatBubbleMine/styles/panel', sub('chat_bubble_mine')],
    ['ChatBubbleMention/base_type', '&"PanelContainer"'],
    ['ChatBubbleMention/styles/panel', sub('chat_bubble_mention')],
    ['ChatQuoteBox/base_type', '&"PanelContainer"'],
    ['ChatQuoteBox/styles/panel', sub('chat_quote')],
    ['ChatQuoteBoxMine/base_type', '&"PanelContainer"'],
    ['ChatQuoteBoxMine/styles/panel', sub('chat_quote_mine')],
    ['ReactionPill/base_type', '&"PanelContainer"'],
    ['ReactionPill/styles/panel', sub('reaction_pill')],
    ['ReactionPillMine/base_type', '&"PanelContainer"'],
    ['ReactionPillMine/styles/panel', sub('reaction_pill_mine')],
    ['ChatTextLabel/base_type', '&"Label"'],
    ['ChatTextLabel/colors/font_color', c('component.chat.text')],
    ['ChatTextLabelMine/base_type', '&"Label"'],
    ['ChatTextLabelMine/colors/font_color', c('component.chat.text_mine')],
    ['ChatMetaLabel/base_type', '&"Label"'],
    ['ChatMetaLabel/colors/font_color', c('component.chat.meta_text')],
    ['ChatMetaLabel/font_sizes/font_size', String(small)],
    ['ChatMetaLabelMine/base_type', '&"Label"'],
    ['ChatMetaLabelMine/colors/font_color', c('component.chat.meta_text_mine')],
    ['ChatMetaLabelMine/font_sizes/font_size', String(small)],
    ['ChatNameLabel/base_type', '&"Label"'],
    ['ChatNameLabel/colors/font_color', c('component.chat.name_text')],
    ['ChatNameLabel/font_sizes/font_size', String(small)],
    ['ChatNameLabel/fonts/font', 'ExtResource("2_body_bold")'],
    ['ReactionLabel/base_type', '&"Label"'],
    ['ReactionLabel/colors/font_color', c('component.chat.reaction_text')],
    ['ReactionLabel/font_sizes/font_size', String(small)],
    ['ReactionLabel/fonts/font', 'ExtResource("2_body_bold")'],
    ['ChatUnreadBadge/base_type', '&"Label"'],
    ['ChatUnreadBadge/colors/font_color', c('component.chat.unread_text')],
    ['ChatUnreadBadge/font_sizes/font_size', String(small)],
    ['ChatUnreadBadge/fonts/font', 'ExtResource("2_body_bold")'],
    ['ChatUnreadBadge/styles/normal', sub('chat_unread')],
    // F112 chat polish: channel tab pills (body / blue title bar of a phone), quick-message chips, composer bar, send.
    ...chatButton('ChatTabPill', c('component.chat.tab_text'), 'chat_pill', 'chat_pill_hover', 'chat_pill_hover'),
    ...chatButton('ChatTabPillSelected', c('component.chat.tab_selected_text'), 'chat_pill_selected', 'chat_pill_selected', 'chat_pill_selected'),
    ...chatButton('ChatTabPillBar', c('component.chat.tab_bar_text'), 'chat_pill_bar', 'chat_pill_bar', 'chat_pill_bar'),
    ...chatButton('ChatTabPillBarSelected', c('component.chat.tab_bar_selected_text'), 'chat_pill_bar_selected', 'chat_pill_bar_selected', 'chat_pill_bar_selected'),
    ...chatButton('ChatQuickChip', c('component.chat.quick_text'), 'chat_quick', 'chat_quick_hover', 'chat_quick_hover'),
    ...chatButton('ChatSendButton', c('component.button.primary.text'), 'chat_send', 'chat_send_pressed', 'chat_send_pressed', 'chat_send_disabled'),
    ...chatButton('ChatFlatIconButton', c('component.button.secondary.text'), 'chat_flat_icon', 'chat_flat_icon_hover', 'chat_flat_icon_hover'),
    ...chatButton('ChatNewPill', c('component.chat.new_pill_text'), 'chat_new_pill', 'chat_new_pill', 'chat_new_pill'),
    ['ChatComposerBar/base_type', '&"PanelContainer"'],
    ['ChatComposerBar/styles/panel', sub('chat_composer_bar')],
    ['ChatComposerBarFocus/base_type', '&"PanelContainer"'],
    ['ChatComposerBarFocus/styles/panel', sub('chat_composer_bar_focus')],
    ['ChatComposerInput/base_type', '&"TextEdit"'],
    ['ChatComposerInput/styles/focus', sub('chat_composer_input')],
    ['ChatComposerInput/styles/normal', sub('chat_composer_input')],
    ['ChatComposerInput/styles/read_only', sub('chat_composer_input')],
    ['CountdownLabel/base_type', '&"Label"'],
    ['CountdownLabel/colors/font_color', c('component.logo.text')],
    ['CountdownLabel/colors/font_outline_color', c('component.logo.outline')],
    ['CountdownLabel/constants/outline_size', String(n('component.logo.outline_width'))],
    ['CountdownLabel/font_sizes/font_size', String(n('component.countdown.font_size'))],
    ['CountdownLabel/fonts/font', 'ExtResource("3_heading")'],
    ['ValueChip/base_type', '&"Label"'],
    ['ValueChip/colors/font_color', c('component.settings.value_text')],
    ['ValueChip/fonts/font', 'ExtResource("2_body_bold")'],
    ['ValueChip/styles/normal', sub('value_chip')],
    ['Scrim/base_type', '&"Panel"'],
    ['Scrim/styles/panel', sub('scrim')],
    ['ScrimNested/base_type', '&"Panel"'],
    ['ScrimNested/styles/panel', sub('scrim_nested')],
    ['WindowTitleBar/base_type', '&"PanelContainer"'],
    ['WindowTitleBar/styles/panel', sub('title_bar')],
    ['WindowTitleLabel/base_type', '&"Label"'],
    ['WindowTitleLabel/colors/font_color', c('component.settings.title_text')],
    ['WindowTitleLabel/font_sizes/font_size', String(heading)],
    ['WindowTitleLabel/fonts/font', 'ExtResource("3_heading")'],
    ['ConfirmTitleBar/base_type', '&"PanelContainer"'],
    ['ConfirmTitleBar/styles/panel', sub('confirm_title_bar')],
    ['ConfirmTitleLabel/base_type', '&"Label"'],
    ['ConfirmTitleLabel/colors/font_color', c('component.settings.confirm_title_text')],
    ['ConfirmTitleLabel/font_sizes/font_size', String(heading)],
    ['ConfirmTitleLabel/fonts/font', 'ExtResource("3_heading")'],
    ['SettingsTabColumn/base_type', '&"PanelContainer"'],
    ['SettingsTabColumn/styles/panel', sub('tab_column')],
    ['TabButton/base_type', '&"Button"'],
    ...fontColors('TabButton', c('component.settings.tab_text')),
    ...iconColors('TabButton', c('component.settings.tab_icon')),
    ['TabButton/constants/h_separation', String(halfSpace)],
    ['TabButton/constants/icon_max_width', String(icon)],
    ['TabButton/styles/disabled', sub('tab_idle')],
    ['TabButton/styles/focus', sub('focus_ring')],
    ['TabButton/styles/hover', sub('tab_hover')],
    ['TabButton/styles/hover_pressed', sub('tab_idle_pressed')],
    ['TabButton/styles/normal', sub('tab_idle')],
    ['TabButton/styles/pressed', sub('tab_idle_pressed')],
    ['TabButtonSelected/base_type', '&"Button"'],
    ...fontColors('TabButtonSelected', c('component.settings.tab_selected_text')),
    ...iconColors('TabButtonSelected', c('component.settings.tab_selected_text')),
    ['TabButtonSelected/constants/h_separation', String(halfSpace)],
    ['TabButtonSelected/constants/icon_max_width', String(icon)],
    ['TabButtonSelected/styles/disabled', sub('tab_selected')],
    ['TabButtonSelected/styles/focus', sub('focus_ring')],
    ['TabButtonSelected/styles/hover', sub('tab_selected')],
    ['TabButtonSelected/styles/hover_pressed', sub('tab_selected_pressed')],
    ['TabButtonSelected/styles/normal', sub('tab_selected')],
    ['TabButtonSelected/styles/pressed', sub('tab_selected_pressed')],
    ['ChatTabButton/base_type', '&"Button"'],
    ...fontColors('ChatTabButton', c('component.settings.tab_text')),
    ...iconColors('ChatTabButton', c('component.settings.tab_icon')),
    ['ChatTabButton/constants/h_separation', String(halfSpace)],
    ['ChatTabButton/constants/icon_max_width', String(icon)],
    ['ChatTabButton/styles/disabled', sub('chat_tab_idle')],
    ['ChatTabButton/styles/focus', sub('focus_ring')],
    ['ChatTabButton/styles/hover', sub('chat_tab_hover')],
    ['ChatTabButton/styles/hover_pressed', sub('chat_tab_idle_pressed')],
    ['ChatTabButton/styles/normal', sub('chat_tab_idle')],
    ['ChatTabButton/styles/pressed', sub('chat_tab_idle_pressed')],
    ['ChatTabButtonSelected/base_type', '&"Button"'],
    ...fontColors('ChatTabButtonSelected', c('component.settings.tab_selected_text')),
    ...iconColors('ChatTabButtonSelected', c('component.settings.tab_selected_text')),
    ['ChatTabButtonSelected/constants/h_separation', String(halfSpace)],
    ['ChatTabButtonSelected/constants/icon_max_width', String(icon)],
    ['ChatTabButtonSelected/styles/disabled', sub('chat_tab_selected')],
    ['ChatTabButtonSelected/styles/focus', sub('focus_ring')],
    ['ChatTabButtonSelected/styles/hover', sub('chat_tab_selected')],
    ['ChatTabButtonSelected/styles/hover_pressed', sub('chat_tab_selected_pressed')],
    ['ChatTabButtonSelected/styles/normal', sub('chat_tab_selected')],
    ['ChatTabButtonSelected/styles/pressed', sub('chat_tab_selected_pressed')],
    ['ToggleSwitch/base_type', '&"CheckButton"'],
    ...fontColors('ToggleSwitch', c('component.toggle.text')),
    ['ToggleSwitch/constants/h_separation', String(halfSpace)],
    // The switch icon keeps its own size (Button's icon_max_width would shrink it to the button icon size).
    ['ToggleSwitch/constants/icon_max_width', '0'],
    ['ToggleSwitch/icons/checked', 'ExtResource("7_toggle_on")'],
    ['ToggleSwitch/icons/checked_disabled', 'ExtResource("7_toggle_on")'],
    ['ToggleSwitch/icons/checked_mirrored', 'ExtResource("7_toggle_on")'],
    ['ToggleSwitch/icons/unchecked', 'ExtResource("8_toggle_off")'],
    ['ToggleSwitch/icons/unchecked_disabled', 'ExtResource("8_toggle_off")'],
    ['ToggleSwitch/icons/unchecked_mirrored', 'ExtResource("8_toggle_off")'],
    ['ToggleSwitch/styles/focus', sub('focus_ring')],
    ['ToggleSwitch/styles/hover', sub('checkbox_hover')],
    ['ToggleSwitch/styles/hover_pressed', sub('checkbox_hover')],
    ['ToggleSwitch/styles/normal', sub('checkbox')],
    ['ToggleSwitch/styles/pressed', sub('checkbox')],
    ['HSlider/icons/grabber', 'ExtResource("6_slider_knob")'],
    ['HSlider/icons/grabber_disabled', 'ExtResource("6_slider_knob")'],
    ['HSlider/icons/grabber_highlight', 'ExtResource("6_slider_knob")'],
    ['HSlider/styles/grabber_area', sub('slider_fill')],
    ['HSlider/styles/grabber_area_highlight', sub('slider_fill')],
    ['HSlider/styles/slider', sub('slider')],
    ['VoiceCaption/base_type', '&"PanelContainer"'],
    ['VoiceCaption/styles/panel', sub('voice_caption')],
    ['VoiceCaptionLabel/base_type', '&"Label"'],
    ['VoiceCaptionLabel/colors/font_color', c('component.voice_caption.text')],
  ];
  return resource('Theme', subs, ext, props, mark(`EduWorld game Theme, ${label}`, version));
}

/** Environment per zone: procedural sky, sky ambient, filmic tonemap and fog (DESIGN_SYSTEM §5.3, F067 light tokens). */
export function formatEnvironment(map, zone, version) {
  const c = (k) => godotColor(map.get(`env.${zone}.${k}`).value);
  const n = (p) => gdFloat(Number(map.get(p).value));
  const subs = [
    { type: 'ProceduralSkyMaterial', id: 'ProceduralSkyMaterial_sky', props: [['sky_top_color', c('sky_top')], ['sky_horizon_color', c('sky_horizon')], ['ground_horizon_color', c('ground_horizon')]] },
    { type: 'Sky', id: 'Sky_main', props: [['sky_material', 'SubResource("ProceduralSkyMaterial_sky")']] },
  ];
  const props = [
    ['background_mode', '2'],
    ['sky', 'SubResource("Sky_main")'],
    ['ambient_light_source', '2'],
    ['ambient_light_color', godotColor(map.get('light.ambient_color').value)],
    ['ambient_light_sky_contribution', '0.0'],
    ['ambient_light_energy', n('light.ambient_energy')],
    ['tonemap_mode', '0'],
    ['tonemap_exposure', n('light.exposure')],
    ['fog_enabled', 'true'],
    ['fog_light_color', c('fog_color')],
    ['fog_density', n('light.fog_density')],
  ];
  return resource('Environment', subs, [], props, mark(`Environment for zone "${zone}"`, version));
}

/** Gradient for a VFX kind (DESIGN_SYSTEM §5.3). */
export function formatGradient(map, kind, version) {
  const stops = map.get(`vfx.${kind}.gradient`).value;
  const offsets = stops.map((s) => gdFloat(s.position).replace(/\.0$/, ''));
  const colors = stops.flatMap((s) => godotColor(s.color).replace(/^Color\(|\)$/g, '').split(', '));
  const props = [['offsets', `PackedFloat32Array(${offsets.join(', ')})`], ['colors', `PackedColorArray(${colors.join(', ')})`]];
  return resource('Gradient', [], [], props, mark(`VFX gradient "${kind}"`, version));
}

/** Shared toon shaders (hand-written, MIT — ADR-0102); the generated presets only carry token uniforms. */
export const TOON_SHADER = 'res://resources/art/shaders/toon.gdshader';
export const OUTLINE_SHADER = 'res://resources/art/shaders/toon_outline.gdshader';
/** Size of the toon shader palette array (`uniform vec4 palette[64]`). */
export const PALETTE_SLOTS_MAX = 64;

/**
 * Ordered palette slots `[{name, color}]` (F067): `art.palette.<name>` tokens sorted by `eduworld.index`.
 * Throws when an index is missing, duplicated or leaves a gap (a slot is addressed by baked meshes).
 */
export function artPaletteSlots(map, tokens) {
  const slots = [...map.keys()].filter((p) => p.startsWith('art.palette.')).map((p) => {
    const index = tokens.get(p)?.extensions?.index;
    if (!Number.isInteger(index)) throw new Error(`${p} needs $extensions.eduworld.index`);
    return { name: p.slice('art.palette.'.length), color: map.get(p).value, index };
  }).sort((a, b) => a.index - b.index);
  slots.forEach((s, i) => { if (s.index !== i) throw new Error(`art.palette index ${i} missing or duplicated (found ${s.index} for ${s.name})`); });
  if (slots.length > PALETTE_SLOTS_MAX) throw new Error(`art.palette has ${slots.length} slots, max ${PALETTE_SLOTS_MAX}`);
  return slots;
}

/**
 * Toon material preset (DESIGN_SYSTEM §5.3): shared toon shader with the art palette and the toon tokens, plus
 * the inverted-hull outline as next pass. `smoothNormals`: baked meshes carry smoothed normals in COLOR for a
 * crack-free outline.
 */
export function formatToonMaterial(map, version, { label, slots, smoothNormals = true, outline = true }) {
  const v = (p) => {
    if (!map.has(p)) throw new Error(`toon material needs token ${p}`);
    return map.get(p).value;
  };
  const ext = [
    { type: 'Shader', path: TOON_SHADER, id: '1_toon' },
  ];
  const subs = [];
  if (outline) {
    ext.push({ type: 'Shader', path: OUTLINE_SHADER, id: '2_outline' });
    subs.push({ type: 'ShaderMaterial', id: 'ShaderMaterial_outline', props: [
      ['render_priority', '0'],
      ['shader', 'ExtResource("2_outline")'],
      ['shader_parameter/outline_color', godotColor(v('outline.color'))],
      ['shader_parameter/outline_width', gdFloat(Number(v('outline.width')))],
      ['shader_parameter/smooth_normals_in_color', String(smoothNormals)],
    ] });
  }
  const props = [['render_priority', '0']];
  if (outline) props.push(['next_pass', 'SubResource("ShaderMaterial_outline")']);
  props.push(
    ['shader', 'ExtResource("1_toon")'],
    ['shader_parameter/palette', `PackedColorArray(${slots.flatMap((s) => colorFloats(s.color)).join(', ')})`],
    ['shader_parameter/palette_size', String(slots.length)],
    ['shader_parameter/albedo', godotColor(v('palette.white'))],
    ['shader_parameter/toon_steps', gdFloat(Number(v('toon.steps')))],
    ['shader_parameter/shadow_tint', godotColor(v('toon.shadow_tint'))],
    ['shader_parameter/rim_strength', gdFloat(Number(v('toon.rim_strength')))],
    ['shader_parameter/band_softness', gdFloat(Number(v('toon.band_softness')))],
  );
  return resource('ShaderMaterial', subs, ext, props, mark(`Toon material preset "${label}"`, version));
}

export const TEXTURED_SHADER = 'res://resources/art/shaders/toon_textured.gdshader';
export const TEXTURED_OUTLINE_SHADER = 'res://resources/art/shaders/toon_textured_outline.gdshader';
/** Shared atlas of the textured character kit (F138, CHARACTER_SYSTEM §4.2; drawn by src/game/tools/blender/chr_atlas.py). */
export const CHR_ATLAS = 'res://assets/models/chr/textured/chr_kit_a_albedo.png';

/**
 * Material preset of the textured characters (F138, ADR-0107): the cel light of the toon tokens on the shared atlas;
 * `tintMode` 0 = atlas colour (chr_cloth), 1 = × skin tone (chr_skin), 2 = × hair colour (chr_hair) on the paint mask
 * (atlas alpha) — the colours are per-instance parameters set by AvatarBuilder. Next pass: the skinned ink outline.
 */
export function formatTexturedMaterial(map, version, { label, tintMode }) {
  const v = (p) => {
    if (!map.has(p)) throw new Error(`textured material needs token ${p}`);
    return map.get(p).value;
  };
  const ext = [
    { type: 'Shader', path: TEXTURED_SHADER, id: '1_shader' },
    { type: 'Shader', path: TEXTURED_OUTLINE_SHADER, id: '2_outline' },
    { type: 'Texture2D', path: CHR_ATLAS, id: '3_atlas' },
  ];
  const subs = [{ type: 'ShaderMaterial', id: 'ShaderMaterial_outline', props: [
    ['render_priority', '0'],
    ['shader', 'ExtResource("2_outline")'],
    ['shader_parameter/outline_color', godotColor(v('outline.color'))],
    ['shader_parameter/outline_width', gdFloat(Number(v('outline.width')))],
  ] }];
  const props = [
    ['render_priority', '0'],
    ['next_pass', 'SubResource("ShaderMaterial_outline")'],
    ['shader', 'ExtResource("1_shader")'],
    ['shader_parameter/atlas', 'ExtResource("3_atlas")'],
    ['shader_parameter/tint_mode', String(tintMode)],
    ['shader_parameter/toon_steps', gdFloat(Number(v('toon.steps')))],
    ['shader_parameter/shadow_tint', godotColor(v('toon.shadow_tint'))],
    ['shader_parameter/rim_strength', gdFloat(Number(v('toon.rim_strength')))],
    ['shader_parameter/band_softness', gdFloat(Number(v('toon.band_softness')))],
  ];
  return resource('ShaderMaterial', subs, ext, props, mark(`Textured character material preset "${label}"`, version));
}

export const ATLAS_SHADER = 'res://resources/art/shaders/toon_atlas.gdshader';
/** Zone atlases of the imported environment kits (F140, WORLD_RENDERING §8.5; drawn by src/game/tools/blender/build_playground.py). */
export const ENV_ATLASES = {
  env_playground_a: { atlas: 'res://assets/models/env/textured/env_playground_a_albedo.png', outline: true },
  // ground pieces and small decor (flowers): the same atlas without the outline pass (one draw call less per mesh)
  env_playground_a_flat: { atlas: 'res://assets/models/env/textured/env_playground_a_albedo.png', outline: false },
};

/**
 * Material preset of an imported environment kit (F140, ADR-0107): the cel light of the toon tokens on the zone atlas
 * (one shared material for every model of the kit, matched by glTF material name), receives the sun shadow and the
 * baked lightmap; next pass: the toon ink outline (normals of the .glb, not COLOR).
 */
export function formatAtlasMaterial(map, version, { label, atlas, outline = true }) {
  const v = (p) => {
    if (!map.has(p)) throw new Error(`atlas material needs token ${p}`);
    return map.get(p).value;
  };
  const ext = [
    { type: 'Shader', path: ATLAS_SHADER, id: '1_shader' },
    { type: 'Texture2D', path: atlas, id: '3_atlas' },
  ];
  const subs = [];
  const props = [['render_priority', '0']];
  if (outline) {
    ext.splice(1, 0, { type: 'Shader', path: OUTLINE_SHADER, id: '2_outline' });
    subs.push({ type: 'ShaderMaterial', id: 'ShaderMaterial_outline', props: [
      ['render_priority', '0'],
      ['shader', 'ExtResource("2_outline")'],
      ['shader_parameter/outline_color', godotColor(v('outline.color'))],
      ['shader_parameter/outline_width', gdFloat(Number(v('outline.width')))],
      ['shader_parameter/smooth_normals_in_color', 'false'],
    ] });
    props.push(['next_pass', 'SubResource("ShaderMaterial_outline")']);
  }
  props.push(
    ['shader', 'ExtResource("1_shader")'],
    ['shader_parameter/atlas', 'ExtResource("3_atlas")'],
    ['shader_parameter/toon_steps', gdFloat(Number(v('toon.steps')))],
    ['shader_parameter/shadow_tint', godotColor(v('toon.shadow_tint'))],
    ['shader_parameter/rim_strength', gdFloat(Number(v('toon.rim_strength')))],
    ['shader_parameter/band_softness', gdFloat(Number(v('toon.band_softness')))],
  );
  return resource('ShaderMaterial', subs, ext, props, mark(`Environment atlas material preset "${label}"`, version));
}

/** '#RRGGBB' → ['r', 'g', 'b', 'a'] float strings of a Godot Color (flat form of PackedColorArray). */
function colorFloats(hex) {
  return godotColor(hex).slice('Color('.length, -1).split(', ');
}

/**
 * Game icon (DESIGN_SYSTEM §2: SVG sources in design/icons/game). `{token.path}` placeholders in the source are
 * replaced by the resolved colour of that token (game context), so icons follow the palette without literals.
 */
export function formatIcon(map, name, source, version) {
  const svg = source.replace(/\{([A-Za-z0-9_.-]+)\}/g, (_, p) => {
    if (!map.has(p)) throw new Error(`icon ${name}: unknown token {${p}}`);
    const value = String(map.get(p).value);
    if (!/^#[0-9A-Fa-f]{6}$/.test(value)) throw new Error(`icon ${name}: {${p}} is not an opaque #RRGGBB colour`);
    return value.toUpperCase();
  });
  return `<!-- ${GENERATED_MARK}. Game icon "${name}" (tokens@${version}), source design/icons/game/${name}.svg. Run make design-tokens. -->\n${svg.trimEnd()}\n`;
}
