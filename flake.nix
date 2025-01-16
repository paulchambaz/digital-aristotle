{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    fenix = {
      url = "github:nix-community/fenix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { self, nixpkgs, fenix }: 
    let
    pkgs = nixpkgs.legacyPackages.x86_64-linux;
    fenixPkgs = fenix.packages.x86_64-linux;

    manifest = (pkgs.lib.importTOML ./Cargo.toml).package;

    buildPkgs = with pkgs; [
      cargo-leptos
      dart-sass
      tailwindcss
      binaryen
      scdoc
      pkg-config
    ];

    libPkgs = with pkgs; [
      openssl_3
    ];

    devPkgs = with pkgs; [
      just
      docker
      trunk
      leptosfmt
      jq
      yq
    ];

    environment = with pkgs; {
    };

    makePkgConfigPath = libPkgs: pkgs.lib.concatStringsSep ":" (map (pkg: "${pkg.dev}/lib/pkgconfig") libPkgs);

    rust-toolchain = fenixPkgs.fromToolchainFile {
      file = ./rust-toolchain.toml;
      sha256 = "sha256-VevqsTerDQC8YZxUzCFnfHZAtS92eKHTmquSllj8D0E=";
    };

    rustPackage = {
      pname = manifest.name;
      version = manifest.version;
      src = self;

      cargoLock.lockFile = ./Cargo.lock;

      nativeBuildInputs = [ rust-toolchain ];
      buildInputs = buildPkgs ++ libPkgs;

      configurePhase = ''
        export PATH=${pkgs.lib.makeBinPath buildPkgs}:$PATH
        export PKG_CONFIG_PATH=${makePkgConfigPath libPkgs}:$PKG_CONFIG_PATH
        export HOME=$(mktemp -d)
      '';

      buildPhase = ''
        cargo leptos build --release -vvv
      '';

      checkPhase = ''
        cargo leptos test --release -vvv
      '';

      installPhase = ''
        mkdir -p $out/bin
        cp target/release/digital-aristotle $out/bin/digital-aristotle
        cp -r target/site $out/
        mkdir -p $out/share/man/man1
        scdoc < digital-aristotle.1.scd > $out/share/man/man1/digital-aristotle.1
      '';

      meta = with pkgs.lib; {
        description = manifest.description;
        homepage = manifest.homepage;
        license = licenses.gpl3Plus;
        maintainers = with maintainers; [ paulchambaz ];
      };
    } // environment;

    shell = {
      buildInputs = buildPkgs ++ libPkgs ++ devPkgs ++ [ rust-toolchain ];
    } // environment;
  in
  {
    packages.x86_64-linux.digital-aristotle = pkgs.rustPlatform.buildRustPackage rustPackage;
    defaultPackage.x86_64-linux = self.packages.x86_64-linux.digital-aristotle;
    devShell.x86_64-linux = pkgs.mkShell shell;
  };
}
