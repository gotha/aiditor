{
  description = "Aiditor - Agent Prompt Capture & Analysis System";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-24.11";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            # Go toolchain
            go_1_22
            gopls
            gotools
            go-tools
            golangci-lint

            # Build tools
            just
            gnumake

            # Development utilities
            git
            curl
            jq

            # SQLite (for CGO dependency)
            sqlite
          ];

          shellHook = ''
            echo "Aiditor development environment"
            echo "Go version: $(go version)"
            echo ""
            echo "Available commands:"
            echo "  just          - Show available recipes"
            echo "  just build    - Build the binary"
            echo "  just test     - Run tests"
            echo "  just lint     - Run linters"
            echo ""
          '';

          # Set CGO flags for sqlite
          CGO_ENABLED = "1";
        };

        packages.default = pkgs.buildGoModule {
          pname = "aiditor";
          version = "0.1.0";
          src = ./.;
          vendorHash = null; # Set to null for initial build, update after first build
          
          CGO_ENABLED = 1;
          
          buildInputs = with pkgs; [
            sqlite
          ];
        };
      }
    );
}
