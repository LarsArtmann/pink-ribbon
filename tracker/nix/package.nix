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

  # go test runs in the sandbox without input devices; the one test that
  # opens a seat skips itself there.
  doCheck = true;

  meta = {
    mainProgram = "pink-ribbon-tracker";
    description = "Dead-reckoning pointer tracker for the pink ribbon overlay";
    platforms = lib.platforms.linux;
  };
}
