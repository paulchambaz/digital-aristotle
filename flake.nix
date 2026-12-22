{
  description = "digital-aristotle — a private tutor";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    claude-code.url = "github:sadjow/claude-code-nix";
  };

  outputs = { self, nixpkgs, flake-utils, claude-code }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
          config.allowUnfreePredicate = pkg: nixpkgs.lib.getName pkg == "claude-code";
        };

        whisperModel = pkgs.fetchurl {
          name = "ggml-small.bin";
          url = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin";
          hash = "sha256-G+OpsgY4Z7k35k4ux0gzZKeZF+FX+pjF2UtcH//qmHs=";
        };

        whisper = pkgs.whisper-cpp.override { vulkanSupport = true; };

        # Checks the mathematics of the tutor: exercises and answers (see verify/).
        mathPython = pkgs.python3.withPackages (ps: with ps; [ sympy mpmath z3-solver scipy numpy networkx pulp pint ]);

        entrypoint = pkgs.writeShellScriptBin "digital-aristotle-entrypoint" ''
          ${whisper}/bin/whisper-server -m ${whisperModel} --host 127.0.0.1 --port 8178 -l fr -t 4 >/dev/null 2>&1 &
          exec ${pkgs.lib.getExe app} "$@"
        '';

        app = pkgs.buildGoModule {
          pname = "digital-aristotle";
          version = "0.1.0";
          src = ./.;
          env.CGO_ENABLED = 0;
          ldflags = [ "-s" "-w" ];
          vendorHash = "sha256-opCFQF75VpkXVHCzTsrj+51/lsw/tXXt+oIWkOgzs9I=";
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
          docker = pkgs.dockerTools.buildLayeredImage {
            name = "digital-aristotle";
            tag = "latest";
            contents = [
              app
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
              mathPython
              pkgs.elan
              pkgs.blender # the emblems of the courses (web/model/courses)
              pkgs.curl
              pkgs.tzdata
              pkgs.dockerTools.fakeNss
            ];
            fakeRootCommands = ''
              mkdir -p data/courses tmp
              chown -R 65534:65534 data
              chmod 1777 tmp
            '';
            config = {
              Entrypoint = [ "/bin/digital-aristotle-entrypoint" ];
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
                "MATH_PYTHON=${mathPython}/bin/python3"
                "ELAN_HOME=/data/lean/elan"
              ];
            };
          };
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools templ tailwindcss_4 typst poppler-utils bubblewrap scdoc git just air hivemind elan blender ] ++ [ whisper mathPython ];
          MATH_PYTHON = "${mathPython}/bin/python3";
          WHISPER_MODEL_FILE = "${whisperModel}";
        };
      }
    );
}
