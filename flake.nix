{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    # rust-overlay.url = "github:oxalica/rust-overlay";
  };

  outputs = { self, nixpkgs }: 
    let
    pkgs = nixpkgs.legacyPackages.x86_64-linux;
    manifest = (pkgs.lib.importTOML ./Cargo.toml).package;

    buildPkgs = with pkgs; [
      # cargo
      rustup
      cargo-leptos
      dart-sass
      trunk
      tailwindcss
      binaryen
      scdoc
      pkg-config
    ];

    libPkgs = with pkgs; [
    ];

    devPkgs = with pkgs; [
      just
      docker
    ];

    environment = with pkgs; {
    };

    rustPackage = {
      pname = manifest.name;
      version = manifest.version;
      src = self;

      cargoLock.lockFile = ./Cargo.lock;

      # rust-bin.nightly.latest.default.override {
      #   targets = [ "wasm32-unknown-unknown" ];
      # }

      nativeBuildInputs = [ pkgs.rust-bin.stable.latest.default ];
      buildInputs = buildPkgs ++ libPkgs;

      configurePhase = ''
        for dep in $buildInputs; do
          export PATH=$dep/bin:$PATH
        done
        # rustup target add wasm32-unknown-unknown
      '';

      buildPhase = ''
        echo "building the program"
        # cargo-leptos build --release -vvv
      '';

      installPhase = ''
      '';

      meta = with pkgs.lib; {
        description = manifest.description;
        homepage = manifest.homepage;
        license = licenses.gpl3Plus;
        maintainers = with maintainers; [ paulchambaz ];
      };
    } // environment;

    shell = {
      buildInputs = buildPkgs ++ libPkgs ++ devPkgs;
    } // environment;
  in
  {
    packages.x86_64-linux.digital-aristotle = pkgs.rustPlatform.buildRustPackage rustPackage;
    defaultPackage.x86_64-linux = self.packages.x86_64-linux.digital-aristotle;
    devShell.x86_64-linux = pkgs.mkShell shell;
  };
}
