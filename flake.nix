{
  description = "Simple flake for QRCode project";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-25.05"; 
  };

  outputs = { nixpkgs, ...}: let
    system = "x86_64-linux";
  in {
    devShells."${system}".default = let 
      pkgs = import nixpkgs {
        inherit system; 
      };
    in pkgs.mkShell {
      packages = with pkgs; [
        air 
      ];

      shellHook = ''
        clear
        export PS1="\[\033[1;32m\][iago@nix:\W]\$\[\033[0m\] "
        alias b="go build main.go"
        alias run="air -c air.toml"
      '';
    };
  };
}
