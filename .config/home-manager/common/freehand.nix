{ lib, fetchPypi, python3Packages, versionCheckHook }:

python3Packages.buildPythonApplication (finalAttrs: {
  pname = "freehand-ai";
  version = "0.1.0";
  pyproject = true;

  src = fetchPypi {
    pname = "freehand_ai";
    inherit (finalAttrs) version;
    hash = "sha256-I4IfU9XXZJ+6eckiDvLI7RFeP4puVZoGUIYdagZae1o=";
  };

  build-system = [ python3Packages.setuptools ];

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
