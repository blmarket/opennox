{
  description = "OpenNox - modern implementation of the Nox game engine";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;
      # OpenNox is built as a 32-bit (GOARCH=386) cgo binary, so everything is
      # taken from the i686 package set.
      systems = [ "x86_64-linux" "i686-linux" ];
      pkgs32 = nixpkgs.legacyPackages.i686-linux;

      opennox = pkgs32.buildGoModule {
        pname = "opennox";
        version = self.shortRev or self.dirtyShortRev or "dev";

        src = ./.;
        modRoot = "src";
        vendorHash = "sha256-BaTJ7hBm5FsI0dkL+vLd4aJ0V/Zn+OagTm6rfQXKgzM=";

        nativeBuildInputs = [ pkgs32.pkg-config ];
        buildInputs = with pkgs32; [ SDL2 openal libx11 libGL ];

        # The C sources are compiled with -Wno-format, which conflicts with
        # the -Werror=format-security hardening flag.
        hardeningDisable = [ "format" ];

        env.GIT_SHA = self.shortRev or self.dirtyShortRev or "";

        # Use the project's own build tool so that tags and ldflags match
        # the official builds.
        buildPhase = ''
          runHook preBuild
          mkdir -p "$out/bin"
          go run ./internal/noxbuild -o "$out/bin"
          runHook postBuild
        '';

        installPhase = ''
          runHook preInstall
          install -Dm644 ../res/opennox_256.png "$out/share/icons/hicolor/256x256/apps/opennox.png"
          for f in ../snap/*.desktop; do
            install -Dm644 "$f" "$out/share/applications/$(basename "$f")"
            sed -i \
              -e 's|''${SNAP}/usr/share/icons/hicolor/256x256/apps/||' \
              -e 's|''${SNAP}/bin/opennox.hd|'"$out"'/bin/opennox-hd|' \
              -e 's|''${SNAP}/bin/|'"$out"'/bin/|' \
              "$out/share/applications/$(basename "$f")"
          done
          runHook postInstall
        '';

        doCheck = false;

        meta = {
          description = "Modern implementation of the Nox game engine";
          homepage = "https://github.com/opennox/opennox";
          license = lib.licenses.gpl3Only;
          mainProgram = "opennox";
          platforms = systems;
        };
      };
    in
    {
      packages = lib.genAttrs systems (_: {
        inherit opennox;
        default = opennox;
      });

      devShells = lib.genAttrs systems (system: {
        default = pkgs32.mkShell {
          inputsFrom = [ opennox ];
          hardeningDisable = [ "format" ];
          packages = with nixpkgs.legacyPackages.${system}; [
            gopls
            clang-tools
            git
          ];
        };
      });
    };
}
