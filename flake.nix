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
      in {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go

            # Infrastructure
            docker-compose

            # Database
            postgresql_18

            # Protocol Buffers
            protobuf
          ];

          shellHook = ''
            export GOPATH="$HOME/go"
            export JAVA_HOME=${pkgs.temurin-bin-21}
            export PROTOC_PATH=${pkgs.protobuf}/bin/protoc
          '';
        };
      });
}
