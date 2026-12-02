---
name: decision-diagrams
description: Use together with `grilling` (or any time you put options to the user to decide between). Adds a rendered diagram for each option of each non-trivial question, so the user can compare options visually. Also when the user says "diagram the options", "show me visually" or "visual grill".
---

# Decision diagrams

Add-on to `grilling`. Grilling decides what to ask. This skill decides how the options look.

## Which questions get diagrams

- Diagram a question when its options differ in structure, flow, layout, ownership, data path or timing.
- Skip a question that is a pure value pick: a version number, a port, a name, a yes/no toggle.
- When unsure, diagram it.

## How

1. Write the round as normal text first, in the grilling format (numbered questions, options, recommendation).
2. Build one HTML page for the whole round:
   - One section per diagrammed question, titled `Q<n> - <question title>`.
   - Options side by side (stacked on narrow widths), one diagram per option, labelled `(a)`, `(b)`, ...
   - Mark the recommended option with a "Recommended" badge.
   - Each diagram shows the same scope, so options compare like for like.
   - Inline SVG or HTML/CSS boxes and arrows. No external scripts or images.
   - Save it as a `.html` file in the session scratch directory, starting with `<!doctype html>` (the preview tool rejects a file without it).
3. Check it with `html_preview`, look at the PNG, fix overlaps or clipped labels.
4. Show it with `html_render`, using the `contentHeight` from the preview.
5. Follow the harness theme rules for `html_render`: theme CSS variables, no page background, fluid widths.

## Diagram content

- Show what actually changes between options: boxes for components, files or people; arrows for data, calls or time.
- Label every box and arrow. One short phrase each.
- Highlight the parts that differ from the other options (use `--primary` or `--warning`); draw shared parts muted.
- Under each diagram, one line: the main cost or risk of that option.

## Without `html_render`

When the harness has no HTML render tool, put an ASCII diagram in a code block under each option instead. Same rules for scope, labels and highlighting (mark differing parts with `*`).
