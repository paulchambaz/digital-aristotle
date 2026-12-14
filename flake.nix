{
  description = "digital-aristotle — a private tutor";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    # Claude Code, kept up to date by its own flake: the Docker image uses it.
    claude-code.url = "github:sadjow/claude-code-nix";
  };

  outputs = { self, nixpkgs, flake-utils, claude-code }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
          config.allowUnfreePredicate = pkg: nixpkgs.lib.getName pkg == "claude-code";
        };

        # The model that writes down the voice (whisper.cpp, small: good French, 466 MB), fixed by its hash.
        whisperModel = pkgs.fetchurl {
          name = "ggml-small.bin";
          url = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin";
          hash = "sha256-G+OpsgY4Z7k35k4ux0gzZKeZF+FX+pjF2UtcH//qmHs=";
        };

        # whisper.cpp on the graphics card (Vulkan: AMD, Intel, Nvidia); without one it runs on the processor.
        whisper = pkgs.whisper-cpp.override { vulkanSupport = true; };

        # The Docker image runs the Whisper server beside the site: it is one container.
        entrypoint = pkgs.writeShellScript "digital-aristotle-entrypoint" ''
          ${whisper}/bin/whisper-server -m ${whisperModel} --host 127.0.0.1 --port 8178 -l fr -t 4 >/dev/null 2>&1 &
          exec ${pkgs.lib.getExe app} "$@"
        '';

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
          whisper-model = whisperModel;
          inherit whisper;
          # Everything to keep lives in /data: conversation, Claude login and sessions.
          docker = pkgs.dockerTools.buildLayeredImage {
            name = "digital-aristotle";
            tag = "latest";
            contents = [
              app # for "digital-aristotle invite" with docker exec
              entrypoint
              whisper
              claude-code.packages.${system}.default
              pkgs.bashInteractive
              pkgs.coreutils
              pkgs.findutils
              pkgs.gnugrep
              pkgs.gnused
              pkgs.git
              pkgs.cacert
              pkgs.typst
              pkgs.poppler-utils
              pkgs.bubblewrap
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
              Entrypoint = [ entrypoint ];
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
                "WHISPER_URL=http://127.0.0.1:8178"
              ];
            };
          };
        };

        # claude is deliberately absent: the dev shell uses the one installed on the host.
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools templ tailwindcss_4 typst poppler-utils bubblewrap git just air hivemind ] ++ [ whisper ];
          # The model is part of the flake: `just whisper` reads it from here.
          WHISPER_MODEL_FILE = "${whisperModel}";
        };
      }
    );
}
