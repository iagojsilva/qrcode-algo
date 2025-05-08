{ pkgs ? import <nixpkgs> {} }:

pkgs.mkShell {
  buildInputs = [
    pkgs.air
  ];

  shellHook = ''
  '';
}
