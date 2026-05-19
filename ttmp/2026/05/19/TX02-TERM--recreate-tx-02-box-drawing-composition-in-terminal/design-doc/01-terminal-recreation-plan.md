---
Title: Terminal Recreation Plan
Ticket: TX02-TERM
Status: active
Topics:
    - terminal-graphics
    - typography
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: artifacts/reference/goal-composition.png
      Note: Primary visual target used for layout planning
    - Path: artifacts/reference/goal-composition.svg
    - Path: cmd/tx02term/main.go
      Note: Implements the planned hand-authored terminal layout
    - Path: internal/termcanvas/canvas.go
      Note: Implements renderer primitives described in the plan
ExternalSources:
    - https://usgraphics.com/static/products/TX-02/images/TX-02-box-drawing.541f94d73270.svg
Summary: Plan for recreating the TX-02 box-drawing composition as Go-generated terminal output.
LastUpdated: 2026-05-19T05:39:00-04:00
WhatFor: Guides implementation of the terminal renderer and screenshot comparison workflow.
WhenToUse: Use while implementing or reviewing the TX02-TERM renderer.
---



# Terminal Recreation Plan

## Executive Summary

Build a Go command-line program that prints a Unicode terminal-art recreation of the TX-02 typographic composition. The output should fit in a fixed terminal grid, use Berkeley Mono for screenshots, and preserve the recognizable boxes, labels, arrows, dotted shadows, and the large lower-right `DISTRIBUTED` frame from the reference SVG.

## Problem Statement

The source artwork is a vector SVG composed mostly of paths, not extractable text. The goal is not pixel-perfect conversion but a visually faithful terminal composition that can be printed, screenshot, and compared with the rendered source reference.

## Proposed Solution

Create a small Go renderer with an in-memory rune canvas. The renderer will provide primitives for:

- Single-line and double-line rectangular boxes.
- Centered multiline labels.
- Orthogonal connector segments and simple arrowheads.
- Dotted/stippled drop shadows using `⠂`, `·`, or `░`-style glyphs.
- Large perimeter frame and labels.

The initial target grid is approximately 112 columns by 46 rows. The Go program prints the canvas to stdout. Screenshot capture will run the program inside a terminal window sized to the grid, using Berkeley Mono if the terminal supports font selection.

## Design Decisions

### Use hand-authored layout coordinates

The reference SVG is path data, so automatic text extraction is not practical. A hand-authored grid preserves editorial control and makes iteration fast.

### Use Unicode box-drawing rather than ASCII only

Unicode box-drawing and arrows more closely match the original artwork: `┌ ┐ └ ┘ ─ │`, `→ ← ▲ ▼`, and dot/shade glyphs for shadows.

### Keep rendering dependency-free

The Go program should use only the standard library. This keeps the terminal output portable and makes `go run ./cmd/tx02term` sufficient for validation.

### Store screenshots under artifacts

Reference and generated visual outputs belong under `artifacts/` so they are easy to compare and do not pollute source directories.

## Key Visual Elements to Preserve

- Top left metadata box:
  - `UWORK®INC`
  - `RFC  9000`
  - `JAN  2026`
- Top center double-bordered title box:
  - `CONTAINERIZATION`
  - `ARCHITECTURE OF`
  - `SCALABLE TECHNOLOGIES`
- Top right novelty box:
  - `*~~~~~~~~*`
  - `DEEP DIVE`
  - `*~~~~~~~~*`
- Left-side `WEB 3.0` trunk with `NO SQL` and `PAAS` boxes.
- Central `WEBSCALE™ / MICROSERVICE`, `JS LIB`, and `OOP / FACTORY` loop.
- `LOG4J` label with left-pointing connector into the microservice area.
- `DATA SEWAGE`, `KUBERPODS`, and `ERR / NOP / SOE` right-side stack.
- Lower-left `AI ENGINE → GIF → JIF` chain connected upward to `FERMION UI`.
- Large lower-right L-shaped frame labeled `DISTRIBUTED`.
- Dotted shadows behind selected boxes and connector regions.

## Alternatives Considered

### Rasterize SVG to terminal blocks

Rejected for this task because it would produce noisy block art rather than a clean typographic terminal composition.

### Parse SVG paths into cells

Rejected for the first implementation because the source lacks semantic text and connectors; path-to-grid conversion would be more complex than a hand-layout renderer.

### Print a static raw string

A raw string would be fastest, but renderer primitives make it easier to adjust coordinates, align labels, and add screenshot variants.

## Implementation Plan

1. Create a Go module and command under `cmd/tx02term`.
2. Implement a rune canvas with drawing primitives.
3. Encode the TX-02 layout with named boxes and connector calls.
4. Add a `--plain` or default mode that prints without ANSI color to keep screenshots crisp.
5. Run `gofmt` and `go test ./...`.
6. Capture terminal screenshots with the output rendered in Berkeley Mono.
7. Update diary, changelog, and doc relations after each meaningful commit.

## Open Questions

- Which terminal emulator is most reliable in this harness for font-specific screenshots?
- Whether stipple should use Braille dots (`⠂`) or lighter shade (`░`) for the closest Berkeley Mono visual match.
- Final grid size after first real screenshot comparison.

## References

- Local SVG: `/home/manuel/code/wesen/2026-05-19--recreate-berkeley-design/artifacts/reference/goal-composition.svg`
- Local PNG: `/home/manuel/code/wesen/2026-05-19--recreate-berkeley-design/artifacts/reference/goal-composition.png`
- Upstream SVG: `https://usgraphics.com/static/products/TX-02/images/TX-02-box-drawing.541f94d73270.svg`
