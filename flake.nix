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
          ] ++ lib.optionals stdenv.isDarwin [
            # macOS-specific dependencies for CGO linking
            darwin.apple_sdk.frameworks.CoreFoundation
            darwin.apple_sdk.frameworks.Security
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

          # CGO disabled - using pure Go SQLite (modernc.org/sqlite)
          CGO_ENABLED = "0";
        };

        packages.default = pkgs.buildGoModule {
          pname = "aiditor";
          version = "0.1.0";
          src = ./.;
          vendorHash = null;
          CGO_ENABLED = 0;
        };
      }
    );
}
