{
  description = "digital-aristotle — a private tutor";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        app = pkgs.buildGoModule {
          pname = "digital-aristotle";
          version = "0.1.0";
          src = ./.;
          vendorHash = "sha256-LIHh8iGlXtc7UQLr3ptF6K48Xnr659LdghVZpuYqO/A=";
          meta.mainProgram = "digital-aristotle";
        };
      in
      {
        packages = {
          default = app;
          docker = pkgs.dockerTools.buildLayeredImage {
            name = "digital-aristotle";
            tag = "latest";
            config = {
              Entrypoint = [ "${pkgs.lib.getExe app}" "-addr" "0.0.0.0:8080" ];
              ExposedPorts."8080/tcp" = { };
            };
          };
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools templ tailwindcss_4 just git ];
        };
      }
    );
}
