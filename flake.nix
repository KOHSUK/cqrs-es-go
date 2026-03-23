{
  description = "cqrs-es-example-go 開発環境";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        # nix-prefetch-url --unpack https://dl.google.com/go/go1.26.1.linux-amd64.tar.gz
        go = builtins.fetchTarball {
          url = "https://dl.google.com/go/go1.26.1.linux-amd64.tar.gz";
          sha256 = "028x3iyrf2wzgfjd1pkq8l54vj7xswls49p9mrqfy93680frhxxz";
        };
      in {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            # Infrastructure
            docker-compose

            # Database
            postgresql_18

            # Protocol Buffers
            protobuf
          ];

          shellHook = ''
            export GOROOT="${go}"
            export GOPATH="$HOME/go"
            export PATH="${go}/bin:$GOPATH/bin:$PATH"
            export JAVA_HOME=${pkgs.temurin-bin-21}
            export PROTOC_PATH=${pkgs.protobuf}/bin/protoc
          '';
        };
      });
}
