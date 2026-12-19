# Roadmap

Long-term direction and raw ideas, not yet refined into actionable tasks.
Bounded, short-term work lives in `TODO_LIST.md`; the dependency reasoning
behind these ideas lives in `STACK.md`.

## Compositors beyond niri

The overlay speaks wlroots layer shell, so Hyprland and sway should work in
principle. The hole probe assumes a compositor re-evaluates input regions on
every region commit; niri does, and that behaviour is what makes the probe
deliver exact positions in 12 to 36 ms (AGENTS.md design facts). Verify that
behaviour per compositor before promising anything.

## Home Manager module

`STACK.md` defers a Home Manager variant until it is wanted: the same options,
a `systemd.user.services` unit in home configuration instead of an NixOS
module. The module logic (`module.nix`) is already option-shaped for it.

## Absolute pointers as a position source

Tablets and other absolute devices currently make the position unknown until
the next probe fix (`internal/app/app.go:87-93`). Reading their absolute
position directly would keep the bow following a tablet pen; the wire format
already carries everything needed for it.

## A compositor pointer decoration API

If Wayland or niri grows a real pointer decoration surface, the tracker, the
dead reckoning and the hole probe all become obsolete: the overlay row in
`STACK.md` carries this as the revisit condition for the whole input design.

## An artist's tool chain for the artwork

`STACK.md`: the Nix-generated SVG stands until an artist wants a real tool
chain. A bridge would need to import external frames and keep the
meta.json sprite contract (`flake.nix:137-161`) honest.
