{ lib
, stdenv
, go
}:

stdenv.mkDerivation {
  pname = "konawalls";
  version = "0.1.0";

  src = lib.cleanSource ../.;

  nativeBuildInputs = [
    go
  ];

  buildPhase = ''
    runHook preBuild
    make build GOCACHE=$TMPDIR/go-build
    runHook postBuild
  '';

  installPhase = ''
    runHook preInstall

    mkdir -p $out/bin
    install -Dm755 ./konawalls $out/bin/konawalls

    runHook postInstall
  '';

  meta = with lib; {
    description = "CLI Tool for quick wallpapers installation";
    license = licenses.mit;
    mainProgram = "konawalls";
  };
}