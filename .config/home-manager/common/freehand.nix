{ lib, fetchFromGitHub, python3Packages, versionCheckHook }:

python3Packages.buildPythonPackage (finalAttrs: {
  pname = "freehand-ai";
  # Unreleased main: 0.1.6 lacks Persistent reasoning (microsoft/FreeHand#555). Go back to fetchPypi at the next release.
  version = "0.1.6-unstable-2026-12-25";
  pyproject = true;

  src = fetchFromGitHub {
    owner = "microsoft";
    repo = "FreeHand";
    rev = "faaeec523becd49dfa66830495ff82f5993212ea";
    hash = "sha256-YBENktof0OxJwzkQlZov3yfIFryTl9bgCSsdMmm28SI=";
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
  preVersionCheck = "version=0.1.6";
  pythonImportsCheck = [ "freehand.cli" "anthropic" ];

  meta = {
    homepage = "https://github.com/microsoft/FreeHand";
    license = lib.licenses.mit;
    mainProgram = "freehand";
  };
})
