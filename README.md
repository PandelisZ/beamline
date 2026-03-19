# Defrag Drift

Defrag Drift is a small Bubble Tea proof of concept for a coding-agent TUI. It renders a deterministic defrag-inspired activity panel with a moving sweep line, compacting blocks, and layered Unicode block textures so the interface feels busy while work is happening.

## Run

```bash
go run .
```

## Controls

- `space` or `p`: toggle running and paused
- `r`: reset the animation
- `q`: quit

## Notes

- Built with `charm.land/bubbletea/v2` and `charm.land/lipgloss/v2`.
- The animation intentionally mixes `░`, `▒`, `▓`, `█`, `▇`, `▆`, `▅`, `▄`, and `▉` to avoid a flat full-block look.
