{
  lib,
  buildGoModule,
  fetchFromGitHub,
  pkg-config,
  wayland,
  libGL,
  libxkbcommon,
  tesseract,
  versionCheckHook,
  nix-update-script,
}:

let
  tesseractWithLanguages = tesseract.override {
    enableLanguages = [
      "deu"
      "eng"
    ];
  };
in
buildGoModule (finalAttrs: {
  pname = "schnapp";
  version = "0.11.0";

  src = fetchFromGitHub {
    owner = "Andiministrator";
    repo = "schnapp";
    tag = "v${finalAttrs.version}";
    hash = "sha256-1K9AF+fKs6MSUUMEczNkbsdafdA1TXEM+/HeGZdDqso=";
  };

  vendorHash = "sha256-n1O6pecp1MwVM57Wk8uuz3Tr4epkpFWkk6CwPHFEaBA=";

  subPackages = [ "cmd/schnapp" ];

  # Upstream builds its patched Gio (third_party/gio) for Wayland only, without Vulkan headers.
  tags = [
    "novulkan"
    "nox11"
  ];

  ldflags = [
    "-s"
    "-w"
    "-X main.version=${finalAttrs.version}"
    # Point the OCR at tesseract in the store instead of wrapping the program:
    # KWin up to 6.7 compares the running executable with Exec= of the desktop file.
    "-X github.com/Andiministrator/schnapp/internal/ocr.paketTesseract=${tesseractWithLanguages}/bin/tesseract"
  ];

  nativeBuildInputs = [ pkg-config ];

  buildInputs = [
    wayland
    libGL
    libxkbcommon
  ];

  # The test suite needs a D-Bus session, specific fonts and external tools (rsvg-convert, dwebp, qpdf).
  doCheck = false;

  postInstall = ''
    install -Dm755 ${finalAttrs.passthru.schnapp-ocr}/bin/schnapp-ocr $out/bin/schnapp-ocr

    # The template starts with comments before [Desktop Entry]; @EXEC@ becomes the store path.
    mkdir -p $out/share/applications
    sed -n '/^\[Desktop Entry\]$/,$p' data/schnapp.desktop.in \
      | sed "s|@EXEC@|$out/bin/schnapp|g" > $out/share/applications/schnapp.desktop

    install -Dm644 brand/logo/svg/schnapp-symbol-dunkel.svg \
      $out/share/icons/hicolor/scalable/apps/schnapp.svg
  '';

  nativeInstallCheckInputs = [ versionCheckHook ];
  doInstallCheck = true;

  passthru = {
    # Separate Go module (tesseract compiled to WebAssembly), used when no tesseract is installed.
    schnapp-ocr = buildGoModule {
      pname = "schnapp-ocr";
      inherit (finalAttrs) version src;
      modRoot = "ocr";
      vendorHash = "sha256-saTojp+5Gpc3j+o7YJajzvyHcDaPSkJUkx8TjrhY+eE=";
      env.CGO_ENABLED = "0";
      ldflags = [
        "-s"
        "-w"
        "-X main.version=${finalAttrs.version}"
      ];
      # The tests run real text recognition, which takes long; upstream CI runs them.
      doCheck = false;
      postInstall = ''
        mv $out/bin/ocr $out/bin/schnapp-ocr
      '';
      meta = finalAttrs.meta // {
        description = "Text recognition helper of Schnapp";
        mainProgram = "schnapp-ocr";
      };
    };

    updateScript = nix-update-script {
      extraArgs = [
        "--subpackage"
        "schnapp-ocr"
      ];
    };
  };

  meta = {
    description = "Screenshot and annotation tool for KDE Plasma on Wayland";
    homepage = "https://github.com/Andiministrator/schnapp";
    changelog = "https://github.com/Andiministrator/schnapp/releases/tag/v${finalAttrs.version}";
    # schnapp-ocr (installed alongside) embeds tesseract, leptonica and the emscripten runtime as prebuilt WebAssembly
    # from a Go module; the other licences come from the compiled-in Go modules (upstream THIRD-PARTY-LICENSES).
    license = with lib.licenses; [
      gpl3Plus
      asl20
      llvm-exception
      bsd2
      bsd3
      mit
      ijg
      libpng2
      zlib
      ncsa
      unlicense
    ];
    sourceProvenance = with lib.sourceTypes; [
      fromSource
      binaryBytecode
    ];
    maintainers = with lib.maintainers; [ andiministrator ];
    # Upstream builds and tests on x86_64 only.
    platforms = [ "x86_64-linux" ];
    mainProgram = "schnapp";
  };
})
