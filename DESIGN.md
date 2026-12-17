---
name: Freefall 机舱
description: 单人本机操作者的机舱仪表——脑墙即首屏，黄铜是唯一的强调色
colors:
  cockpit-charcoal: "#16151a"
  panel: "#1d1b22"
  panel-raised: "#232028"
  hairline: "#312d38"
  hairline-strong: "#3d3846"
  bone: "#ece7df"
  ash: "#a49d90"
  brass: "#d9a441"
  brass-dim: "#8a6a2c"
  brass-lit: "#e6b558"
  brass-ink: "#221c0d"
  ok-green: "#7cc47f"
  err-clay: "#e06c5a"
  well: "#100f14"
  field: "#131117"
  log-ink: "#cfc9be"
  placeholder: "#7d7768"
  selected: "#2a2433"
  toast-ground: "#2a1512"
typography:
  display:
    fontFamily: "var(--mono)"
    fontSize: "17px"
    fontWeight: 600
    letterSpacing: "0.02em"
  headline:
    fontFamily: "ui-sans-serif, system-ui, 'Segoe UI', 'Microsoft YaHei', sans-serif"
    fontSize: "15px"
    fontWeight: 600
    letterSpacing: "0.02em"
  title:
    fontFamily: "ui-sans-serif, system-ui, 'Segoe UI', 'Microsoft YaHei', sans-serif"
    fontSize: "13px"
    fontWeight: 600
  body:
    fontFamily: "ui-sans-serif, system-ui, 'Segoe UI', 'Microsoft YaHei', sans-serif"
    fontSize: "14px"
    lineHeight: 1.5
  label:
    fontFamily: "ui-sans-serif, system-ui, 'Segoe UI', 'Microsoft YaHei', sans-serif"
    fontSize: "11px"
    fontWeight: 600
    letterSpacing: "0.12em"
  data-mono:
    fontFamily: "var(--mono)"
    fontSize: "12px"
    lineHeight: 1.5
rounded:
  sm: "5px"
  md: "7px"
  lg: "8px"
  xl: "10px"
  pill: "20px"
spacing:
  xs: "3px"
  sm: "8px"
  md: "10px"
  lg: "12px"
  xl: "14px"
  xxl: "16px"
  page: "20px"
components:
  panel:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.xl}"
    padding: "14px"
  button-default:
    backgroundColor: "{colors.panel-raised}"
    textColor: "{colors.bone}"
    rounded: "{rounded.md}"
    padding: "6px 12px"
  button-default-hover:
    backgroundColor: "{colors.panel-raised}"
  button-primary:
    backgroundColor: "{colors.brass}"
    textColor: "{colors.brass-ink}"
    rounded: "{rounded.md}"
    padding: "6px 12px"
  button-primary-hover:
    backgroundColor: "{colors.brass-lit}"
  button-danger:
    backgroundColor: "{colors.panel-raised}"
    textColor: "{colors.err-clay}"
    rounded: "{rounded.md}"
    padding: "6px 12px"
  input-field:
    backgroundColor: "{colors.field}"
    textColor: "{colors.bone}"
    rounded: "{rounded.md}"
    padding: "7px 9px"
  brain-card:
    backgroundColor: "{colors.panel-raised}"
    rounded: "{rounded.lg}"
    padding: "10px 12px"
  brain-card-off:
    backgroundColor: "{colors.panel-raised}"
  brain-slot:
    backgroundColor: "{colors.panel-raised}"
    textColor: "{colors.ash}"
    rounded: "{rounded.lg}"
    height: "74px"
  log-stream:
    backgroundColor: "{colors.well}"
    textColor: "{colors.log-ink}"
    rounded: "{rounded.lg}"
    padding: "10px"
    typography: "{typography.data-mono}"
  profile-row:
    backgroundColor: "transparent"
    textColor: "{colors.bone}"
    rounded: "{rounded.md}"
    padding: "8px"
  profile-row-selected:
    backgroundColor: "{colors.selected}"
  tag:
    textColor: "{colors.ash}"
    rounded: "{rounded.pill}"
    padding: "1px 7px"
  toast:
    backgroundColor: "{colors.toast-ground}"
    textColor: "{colors.err-clay}"
    rounded: "{rounded.lg}"
    padding: "10px 14px"
---

# Design System: Freefall 机舱

## Overview
**Creative North Star: "The Cockpit Instrument Panel"**

This is a panel of instruments, not a page of content. Everything the operator needs to run several brains at once sits on one charcoal field, and the first thing that field shows is the wall: one card per brain, its handle in brass monospace, its port beneath, its state in words, and the one action that matters within thumb reach. There is no configuration form as the home surface; the form lives below and to the right, where it belongs when the question is not "what is running" but "what am I about to run".

Depth is tonal, never atmospheric. The world steps through four values of the same charcoal — field, base, panel, raised panel — and separates them with single-pixel hairlines. There are no gradients, no glows, no blurs, and exactly one shadow in the entire system, on the hover tooltip. Brass is the only accent that means "act on this"; green and clay mean "alive" and "dead" and never decorate. Numbers are monospace so that a wall of eight cards keeps its columns still while ports and exit codes change under it.

Dashed edges mean "not yet a thing": an empty slot on the wall, an empty log. Everything that exists has a solid edge.

**Key Characteristics:**
- Charcoal-on-charcoal tonal layering; hairlines do the separating, shadows do not.
- Brass `#d9a441` is the single accent and the single signal for action.
- Status lives on the card's left edge as a 3px bar, never as a badge, chip, or glow.
- Every number — handle, port, count, exit code — is monospace.
- The wall is the first viewport; the launch pad is second; profiles and config are the two-column tail.

## Colors
A near-black charcoal field with one warm brass accent and two cold status hues that never mix into the chrome.

### Primary
- **Brass** (#d9a441): the accent and the primary button fill. Also the running-brain count in the wall heading and the brain handle on every card.
- **Brass-lit** (#e6b558): primary button hover only.
- **Brass-dim** (#8a6a2c): the quiet brass — default-button hover border, selected-profile outline, input focus ring, log text selection. It is brass at rest-distance, not a second accent.
- **Brass-ink** (#221c0d): text on brass. The only dark-on-light pairing in the world.

### Secondary
- **Ok-green** (#7cc47f): the left edge of a running brain card, the running status line, the live bridge dot, and the key-count marker. State only.
- **Err-clay** (#e06c5a): the left edge of nothing — it marks danger actions, the downed bridge dot, and the toast. State and consequence only.

### Neutral
- **Cockpit-charcoal** (#16151a): the page field.
- **Panel** (#1d1b22): every `.panel` and the header bar.
- **Panel-raised** (#232028): brain cards, default buttons, tip glyphs, profile hover.
- **Hairline** (#312d38): panel, card, input, and tag borders.
- **Hairline-strong** (#3d3846): button borders, tip borders, scrollbar thumb.
- **Bone** (#ece7df): body text.
- **Ash** (#a49d90): labels, muted copy, panel headings, off-state card edge, ports, exit-state text.
- **Well** (#100f14): the log stream, the tooltip, the scrollbar track — anything recessed below the panel.
- **Field** (#131117): input, select, and textarea backgrounds. Darker than the page itself, so a field reads as a hole.
- **Log-ink** (#cfc9be): log text, a step down from bone so a wall of monospace does not shout.
- **Placeholder** (#7d7768): placeholder text only.
- **Selected** (#2a2433): the selected profile row.
- **Toast-ground** (#2a1512): the toast, clay's own ground rather than a panel.

### Named Rules
**The Brass Means Act Rule.** Brass fills only the primary button and marks only what the operator can act on — a handle, a count, a hover. If a surface is brass and you cannot click it, it is wrong. Green and clay never appear in chrome; they appear only where a brain is alive or a thing failed.

**The Numbers Are Monospace Rule.** Every digit the wall shows — brain handle, port, run count, exit code — is `var(--mono)`. A proportional digit makes a wall of cards shift columns every two seconds as the poll re-renders.

**The Dashed Edge Is Absence Rule.** Dashed borders appear on exactly two things: an empty wall slot and an empty log. Anything with real content has a solid 1px hairline.

## Typography
One sans for words, one monospace for numbers. The sans is the platform stack (`ui-sans-serif, system-ui, "Segoe UI", "Microsoft YaHei", sans-serif`) because the UI is Chinese-language and must render on the operator's machine without a fetch; the mono is `ui-monospace, "Cascadia Mono", Consolas, monospace`. No webfont is ever added — the single-file, no-external-dependency constraint is a visual constraint too.

### Hierarchy
- **Display** (mono, 17px, 600, +0.02em): the brain handle on a wall card. The largest thing on the wall and the only place mono goes this big.
- **Headline** (sans, 15px, 600, +0.02em): the `Freefall 机舱` wordmark, with 机舱 in brass.
- **Title** (sans, 13px, 600): the brain's display name on its card, ellipsized to one line.
- **Body** (sans, 14px/1.5): everything else, including all buttons and fields, which inherit it.
- **Label** (sans, 11px, 600, +0.12em, uppercase): panel headings, with a brass `<b>` for the live number inside them.
- **Data-mono** (mono, 12px/1.5): the log stream, tags, and the key-count marker.

Section headings are 11px uppercase with wide tracking and ash color; they are panel titles, not display type, and never carry a body-size counterpart.

## Layout
A single centered column, `max-width: 1280px`, with `16px 20px` padding and a `14px` vertical rhythm between sections. The wall is a grid of `repeat(auto-fill, minmax(240px, 1fr))` at a `10px` gap, so cards reflow by width rather than by breakpoint. The launch pad is one wrapping flex row: the task field takes `flex: 1 1 320px`, the four controls are fixed-width (`150px`, `76px`, `130px`, and the run button auto), and the row wraps rather than scrolls. Below that, a `250px 1fr` two-column grid puts profiles beside agent config, collapsing to one column at `820px`; the config's own two-column field grid collapses at `560px`. The header is a full-bleed bar with a flex spacer pushing the binary tag to the right.

Spacing is a 7-value rhythm — 3, 8, 10, 12, 14, 16, 20 — where 10px is the card gap, 14px is the section gap, and 20px is page gutter. There is no 4px step; anything smaller than 8px is a control's internal padding, not layout.

## Elevation & Depth
Flat, with tonal layering doing all the work. A recessed field (`#131117`) sits in a panel (`#1d1b22`) which sits on the page (`#16151a`); a raised element (`#232028`) sits inside a panel. Nothing floats.

**Shadow Vocabulary**
- `0 2px 8px rgba(0,0,0,.5)` — the hover/click-pinned tooltip only. This is the only shadow in the system.

There are no transitions anywhere: hover, focus, selection, and the polling re-render are all instantaneous, matching an instrument that reads the truth now rather than animating toward it.

## Shapes
Radii step by role, not by size: `10px` for a panel, `8px` for anything inside a panel that holds content (brain card, log, toast), `7px` for anything the operator touches (button, input, select, textarea, profile row), `5px` for the tooltip and scrollbar thumb, and a `20px` pill for tags. A card's radius is always two steps tighter than the panel that contains it.

Borders are 1px hairlines everywhere, with one exception that carries meaning: the brain card's `3px` left edge, which is the card's state indicator. Dashed borders mark absence only. The tip glyph and the bridge dot are circles (`border-radius: 50%`).

## Components

### Panels
A charcoal slab (`#1d1b22`, 1px `#312d38`, 10px radius, 14px padding) with an 11px uppercase ash heading whose live number is brass. Panels never nest and never overlap; the two-column tail is the only place two sit side by side.

### Buttons
Default: raised-panel ground, bone text, hairline-strong border, 7px radius, `6px 12px`. Hover raises the border to brass-dim and the text to brass — the button lights up, it does not fill. Primary: brass fill, brass-ink text, brass border; hover lifts the fill to brass-lit and keeps the ink. Danger: default geometry with clay text, and clay border on hover. Disabled is `opacity: .45` with `cursor: not-allowed`. Card buttons shrink to `3px 10px` at 12px. Focus-visible is a 2px brass ring at `1px` offset on buttons, rows, and tips.

### Inputs
Field-dark ground (`#131117`), bone text, hairline border, 7px radius, `7px 9px`, full width by default. Focus is a 2px brass-dim ring drawn inside the field (`outline-offset: -1px`) so the ring never breaks a panel's edge. Placeholders are `#7d7768` at full opacity.

### Brain Card (Signature)
The wall's unit. Raised-panel ground, hairline border, 8px radius, `10px 12px`, and a `3px` left edge in ok-green when running or ash when exited. Inside: the mono brass handle at 17px beside a 13px ellipsized name on a baseline row, the port below in 15px mono ash, the state line in 11px (green when running, ash when exited with its code), and one button — 停止 on a running card, 启动 on a dead one. The card never hides its action.

### Brain Slot
The wall's placeholder: same geometry and 8px radius, but a dashed hairline-strong left edge, ash text, centered, and a `74px` min-height. Two of them render when no brain has ever run.

### Log Stream
A well-dark (`#100f14`) 1px-hairline slab, 8px radius, 10px padding, `max-height: 300px` with overflow, 12px/1.5 mono in `#cfc9be`, `pre-wrap` with word-break. It keeps its own scroll position across every 2-second poll. Empty state flips the border to dashed and the text to ash. Selection is brass-dim on white. Its scrollbar is 10px with a hairline-strong thumb.

### Profile Row
A borderless full-width button, 7px radius, `8px` padding, transparent at rest, raised-panel on hover. Selected is `#2a2433` with a 1px brass-dim outline and `aria-selected="true"`. The name ellipsizes; a mono ok-green `key×N` marker rides at the right.

### Tag
An 11px mono pill: 20px radius, `1px 7px`, hairline border, ash text. Used for the header's binary versions.

### Toast
Fixed bottom-right, `max-width: 420px`, clay ground with a clay border and clay text, 8px radius, `10px 14px`, 13px. It is the only error surface; every action clears it before it fires.

### Tip
A 15px circle, raised-panel ground, hairline-strong border, brass `?` at 10px. Its tooltip is a well-dark 230px card at 5px radius with the single system shadow, opened by hover and pinned by click.

## Do's and Don'ts

### Do:
- Do put the wall first: brain cards above the launch pad, above profiles and config, in that order.
- Do keep the left-edge 3px status bar as the only per-brain state indicator on a card.
- Do set every number in `var(--mono)` so the wall's columns hold while it polls.
- Do use brass-dim `#8a6a2c` for quiet brass — focus rings, hover borders, selection — and brass `#d9a441` only for the primary fill, the live count, and a handle.
- Do separate surfaces with a 1px hairline and a tonal step, never with a shadow.
- Do give a dead brain card a forward action (启动), not just a status.
- Do collapse the two-column tail at 820px and the field grid at 560px.

### Don't:
- Don't add a gradient, a glow, a blur, or a second shadow — the tooltip's `0 2px 8px rgba(0,0,0,.5)` is the whole vocabulary.
- Don't add a webfont or any external asset; the stack is the platform sans and the platform mono.
- Don't use ok-green or err-clay in chrome, headings, or decoration; they mean alive and failed.
- Don't make a config form the first surface, and don't move the wall below the launch pad.
- Don't add a transition to hover, focus, or the poll re-render.
- Don't use a solid border on an empty slot or an empty log; dashed means absent.
- Don't widen a brain card below 240px or tighten the wall gap below 10px.
- Don't set a card's radius larger than the panel containing it, or a touched control's below 7px.