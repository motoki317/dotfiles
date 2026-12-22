{ lib, fetchPypi, python3Packages, versionCheckHook }:

python3Packages.buildPythonPackage (finalAttrs: {
  pname = "freehand-ai";
  version = "0.1.6";
  pyproject = true;

  src = fetchPypi {
    pname = "freehand_ai";
    inherit (finalAttrs) version;
    hash = "sha256-gynoSpiX08FuYjVEYr0PnA/ALiV1Gt3XyBlcZP3Fr7U=";
  };

  build-system = [ python3Packages.setuptools ];

  # FreeHand caps anthropic below 2 for the x-api-key auth of Anthropic-compatible endpoints, which we do
  # not use; nixpkgs ships 2.x, which 0.1.0 already ran on.
  pythonRelaxDeps = [ "anthropic" ];

  dependencies = with python3Packages; [
    anthropic
    pillow
    prompt-toolkit
    rich
  ];

  nativeCheckInputs = [ versionCheckHook ];
  pythonImportsCheck = [ "freehand.cli" "anthropic" ];

  meta = {
    homepage = "https://github.com/microsoft/FreeHand";
    license = lib.licenses.mit;
    mainProgram = "freehand";
  };
})
