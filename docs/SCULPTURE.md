# Sculpture

Marchine generates one normalized fightstick drawing at runtime in `internal/ui/sculpture.go`.
It is an original technical sketch: eight staggered buttons, joystick shaft and solid ball,
shallow enclosure and subtle depth line. There is no embedded fightstick asset or static
size tier. The separate Credits art remains unchanged.

- Approved V6 retro pixel-art geometry uses 2×2 quadrant blocks per terminal cell.
  No physical-screen or DPI queries. Scheme B uses Muted for enclosure and mounting
  ring, Border for buttons and shaft, Accent for the solid ball, across all themes.
- The renderer chooses the largest complete width fitting both axes, between 44
  and 48 columns, with 14–15 rows, then centers it horizontally. The 16:5 cell
  aspect preserves the approved prototype. Never crop or insert static artwork.
- Detail space is reserved for the title, curated metadata and status first. When
  there is too little room for a legible complete fightstick, omit the decoration.
  This is not an application error.
- Drawing work and raster allocations are bounded by the 48-column ceiling.
  No external dependency, timer, background worker, image protocol or geometry manager.

Tests assert continuous sizing, bounds, complete geometry, eight button ring centers,
solid ball, determinism and the responsive library. Benchmark with
`go test -mod=vendor ./internal/ui -run '^$' -bench BenchmarkFightstickSculpture -benchmem`.
Actual font/glyph appearance, legibility and aesthetic acceptance require native review.
