{ lib, fetchPypi, python3Packages, versionCheckHook }:

python3Packages.buildPythonPackage (finalAttrs: {
  pname = "freehand-ai";
  version = "0.1.2";
  pyproject = true;

  src = fetchPypi {
    pname = "freehand_ai";
    inherit (finalAttrs) version;
    hash = "sha256-XC/85AcqDIBDodPhVGvE4c5RNo+Pd2I82nMIZyZ6zig=";
  };

  build-system = [ python3Packages.setuptools ];

  # 0.1.2 caps anthropic below 2 for the x-api-key auth of Anthropic-compatible endpoints, which we do
  # not use; nixpkgs ships 2.x, which 0.1.0 already ran on.
  pythonRelaxDeps = [ "anthropic" ];

  dependencies = with python3Packages; [
    anthropic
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
