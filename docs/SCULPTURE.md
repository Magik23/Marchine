# Sculpture

Marchine restores the original embedded `internal/ui/fightstick.ans` asset (62 × 22 cells), rendered in the active theme Accent. The procedural quadrant renderer has been removed. The separate Credits art is unchanged.

- Preserve original glyphs and shading at native cell geometry; never resample or crop horizontally.
- Reserve the asset width plus four cells when the name-first list can retain at least 44 cells. Narrow grids prioritize metadata and omit artwork when it cannot fit.
- Reserve title, metadata and status height first. The original stable vertical center crop is permitted down to 12 rows; below that omit artwork. Retain the blank row below artwork before the separator.
- Native font zoom enlarges ASCII glyphs along with text. A smaller handcrafted asset is a future design task, not an automatic resampling operation.
- No physical-screen queries, DPI handling, timers or image protocols.

Tests verify native asset geometry, original edge rows, centering, crop and visibility rules, and responsive panel bounds. Native visual acceptance remains required.
