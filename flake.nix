{
  description = "digital-aristotle — a private tutor";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
          config.allowUnfreePredicate = pkg: nixpkgs.lib.getName pkg == "claude-code";
        };

        app = pkgs.buildGoModule {
          pname = "digital-aristotle";
          version = "0.1.0";
          src = ./.;
          env.CGO_ENABLED = 0;
          ldflags = [ "-s" "-w" ];
          vendorHash = "sha256-FpjOIruA0ClvZz3ERDl+GyQMCPIuwTxFJhgFMwp1fNU=";
          nativeBuildInputs = [ pkgs.templ pkgs.tailwindcss_4 ];
          preBuild = ''
            if [ -f web/input.css ]; then
              templ generate
              tailwindcss -i web/input.css -o web/assets/app.css --minify
            fi
          '';
          meta.mainProgram = "digital-aristotle";
        };
      in
      {
        packages = {
          default = app;
          # Everything to keep lives in /data: conversation, Claude login and sessions.
          docker = pkgs.dockerTools.buildLayeredImage {
            name = "digital-aristotle";
            tag = "latest";
            contents = [
              app # for "digital-aristotle invite" with docker exec
              pkgs.claude-code
              pkgs.bashInteractive
              pkgs.coreutils
              pkgs.findutils
              pkgs.gnugrep
              pkgs.gnused
              pkgs.git
              pkgs.cacert
              pkgs.typst
              pkgs.tzdata
              pkgs.dockerTools.fakeNss
            ];
            # A new volume inherits the ownership of the image directory.
            fakeRootCommands = ''
              mkdir -p data tmp
              # A new volume gets a writable copy of the courses: the site writes there.
              cp -r ${./courses} data/courses
              chmod -R u+w data/courses
              chown -R 65534:65534 data
              chmod 1777 tmp
            '';
            config = {
              Entrypoint = [ (pkgs.lib.getExe app) ];
              Cmd = [ "-addr" "0.0.0.0:8080" "-data" "/data" "-courses" "/data/courses" ];
              ExposedPorts."8080/tcp" = { };
              Volumes."/data" = { };
              User = "65534:65534";
              Env = [
                "HOME=/data/home"
                "CLAUDE_CONFIG_DIR=/data/claude"
                "SSL_CERT_FILE=/etc/ssl/certs/ca-bundle.crt"
                "PATH=/bin"
                "SHELL=/bin/bash"
                "DISABLE_AUTOUPDATER=1"
              ];
            };
          };
        };

        # claude is deliberately absent: the dev shell uses the one installed on the host.
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools templ tailwindcss_4 typst git just air hivemind whisper-cpp ];
        };
      }
    );
}
