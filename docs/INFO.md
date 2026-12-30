# Marchine HELP, User Guide and About

Shortcut examples in this document are built-in defaults. The in-app HELP and USER GUIDE show effective bindings; see the [User Guide](../internal/ui/USERGUIDE.md#configuration-and-troubleshooting) for optional configuration.

HELP is Marchine's searchable, continuously scrolling shortcut reference.
USER GUIDE is a separate offline reading view backed by the single embedded
[User Guide](../internal/ui/USERGUIDE.md). ABOUT contains project information,
credits, the license and static terminal artwork.

| Section | Keyboard | Windows controller | Linux controller |
| --- | --- | --- | --- |
| HELP | I / F1 / Ctrl+K | X | X |
| USER GUIDE | G / F2 | View+Y | A in HELP |
| SETUP | S / F3 | View+LB | Use keyboard |
| APPEARANCE | A / F4 | View+RB | View+LB |
| ABOUT | O / F9 / Ctrl+G | View+B | Menu |
| FULLSCREEN (private Windows host) | Ctrl+F / F11 | View+LT | Terminal/compositor |

Hold View first for controller chords. Ordinary section shortcuts share a
source return point. GUIDE returns to its originating view; from HELP it
preserves the accepted search and reading position. Nested operations retain
their drafts: use F1/Ctrl+K or X to suspend an operation in contextual HELP
(View in the form virtual keyboard), then Back to resume. Active text entry
and confirmation dialogs retain priority.

Search HELP with / or the controller search action (Windows Y, Linux View+B).
Enter applies, Esc cancels active search, and Esc/B clears an accepted filter
before ordinary Back. Navigate with Up/Down, Left/Right for pages, or
PgUp/PgDn/Home/End. The legacy Linux triggers also page HELP.

F switches the session's keyboard/controller footer hints; Windows LT does
the same outside text entry and confirmations. F6 or controller View switches
the footer during physical text editing. The open controller virtual
keyboard always displays its local controls. The full platform-specific
reference remains in HELP rather than in every compact footer.

The current release number appears in the source bar; use
`marchine --version` for the full build identifier. Appearance selections are
persistent; terminal font/window geometry is not. Windows display rotation
uses Ctrl+R or View+RT; Linux View+RB invokes optional Hypr Rotate.
For details of configuration, imported games, playlists and safeguards, read
the [README](../README.md), [User Guide](../internal/ui/USERGUIDE.md) and
[Setup guide](SETUP.md).
