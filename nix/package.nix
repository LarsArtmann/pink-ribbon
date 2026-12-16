{
  lib,
  buildGoModule,
  pkg-config,
  libinput,
  udev,
  version,
}:
buildGoModule {
  pname = "pink-ribbon-tracker";
  inherit version;

  src = lib.cleanSource ../.;
  # The module has no dependencies beyond the standard library, so there is
  # nothing to vendor. libinput and libudev are linked through cgo.
  vendorHash = null;

  nativeBuildInputs = [pkg-config];
  buildInputs = [
    libinput
    udev
  ];

  env.CGO_ENABLED = "1";

  ldflags = [
    "-s"
    "-w"
  ];

  # The cgo binding is behind the "libinput" build tag, so plain go build,
  # go vet and the linters compile the stub and need no libinput headers.
  # The package always builds the real one.
  tags = ["libinput"];

  # The main package is not at the module root.
  subPackages = ["cmd/pink-ribbon-tracker"];

  # go test runs in the sandbox without input devices; the one test that
  # opens a seat skips itself there. The race detector runs here because
  # BuildFlow cannot enable it without headers.
  doCheck = true;
  checkFlags = ["-race"];

  meta = {
    mainProgram = "pink-ribbon-tracker";
    description = "Dead-reckoning pointer tracker for the pink ribbon overlay";
    homepage = "https://github.com/LarsArtmann/pink-ribbon";
    license = lib.licenses.mit;
    maintainers = [
      {
        name = "Lars Artmann";
        email = "git@lars.software";
        github = "LarsArtmann";
      }
    ];
    platforms = lib.platforms.linux;
  };
}
