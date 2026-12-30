# Hide and Seek

[Visit hns.chaoscore.org](https://hns.chaoscore.org) · [Theron Steinbrecher](https://theronstein.com/projects#code) · Go · templ · SQLite · htmx

[![Hide and Seek website artwork](static/img/og.jpg)](https://hns.chaoscore.org)

A playable-class guide and map gallery for the Godot remake of a multiplayer Doom mod. The site also documents the [original 32-player server](content/pages/the-original-mod.md).

## Explore the implementation

- **Trace a class selection.** Start with the [class records](content/data/classes.yaml) and follow the default selection into the [view components](views/parts.templ). Each record connects the team, portrait, movement speed and abilities.
- **Check incomplete content.** The [arena catalog](content/data/arenas.yaml) tracks screenshot availability. The [validator](internal/content/load.go) checks the references before the server starts.
- **Rebuild the artwork.** The [asset pipeline](tools/build_assets.py) prepares portraits, fonts and clips. It takes a separate game checkout through `HNS_GAME`. The rendered assets here are enough to build the website. Video clips in this snapshot are silent.

For the original game's bot logic, see [Doom Hide and Seek](https://github.com/TheronStein/doom-hide-and-seek). Its Python tests can run without the game.

## Run locally

Use Go 1.27.4 or newer. Generated Go views, static files and the public content are included.

```sh
go test ./...
go run . import
go run .
```

Open [127.0.0.1:8091](http://127.0.0.1:8091). The import command validates the content and rebuilds the SQLite index in `data/`. The server also runs this step on startup. Set `DATA_DIR` to use a different writable directory.

The [editing guide](content/README.md) covers Markdown and YAML. Run `templ generate` after editing a `.templ` file. On x86-64 Linux, `nix develop` provides the tools and the `site-dev` live reload command. Use `nix build` to package the server.

This is a public source snapshot. Deployment settings stay outside the project. The site includes [htmx](https://htmx.org/) and font notices under [static](static/). Credits for artwork and game content remain with their creators.
