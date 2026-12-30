# flake.nix
# System: hns-site
# Dev shell for the Hide and Seek website (Go, templ, `site-dev` live reload) and its
# deployable package (`nix build` → result/bin/hns-site).
#
# Enter: `nix develop`, or `direnv allow` once (.envrc: `use flake`).
{
  description = "Hide and Seek website (Go + templ + htmx): package and dev shell";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = {
    self,
    nixpkgs,
    ...
  }: let
    system = "x86_64-linux";
    pkgs = import nixpkgs {inherit system;};
    # templ's watch mode regenerates views, restarts the server on .go/.templ/static
    # changes and on content/ edits (.md, .yaml, images; the server rebuilds its
    # content database at start), and its proxy reloads the browser.
    site-dev = pkgs.writeShellScriptBin "site-dev" ''
      exec templ generate --watch \
        --proxy="http://127.0.0.1:8091" --proxyport=8191 \
        --watch-pattern='(.+\.go$)|(.+\.templ$)|(.+_templ\.txt$)|(.+\.css$)|(.+\.js$)|(.+\.svg$)|(.+\.md$)|(.+\.ya?ml$)|(.+\.(png|jpe?g|gif|webp|avif)$)' \
        --cmd="go run ."
    '';
    # The deployable server: one static binary (CGO off: modernc.org/sqlite is pure Go;
    # templ output is committed, so no templ step). Tests run in checkPhase against the
    # real content/ tree, so a build with invalid content fails here, not at deploy.
    hns-site = pkgs.buildGoModule {
      pname = "hns-site";
      version = self.shortRev or self.dirtyShortRev or "dev";
      src = self;
      vendorHash = "sha256-vsxTzGU2UwcMQKKepLKYwsFt4NhdpscasI32r189zEw=";
      env.CGO_ENABLED = "0";
      ldflags = ["-s" "-w"];
      meta = {
        description = "Hide and Seek website server (content and static files embedded)";
        mainProgram = "hns-site";
        platforms = pkgs.lib.platforms.linux;
      };
    };
  in {
    packages.${system}.default = hns-site;

    devShells.${system}.default = pkgs.mkShell {
      packages = with pkgs; [
        go
        gopls
        gofumpt
        templ # .templ -> _templ.go (CLI version must match go.mod's github.com/a-h/templ)
        site-dev
      ];
    };
  };
}
