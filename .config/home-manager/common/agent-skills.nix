{ config, lib, ... }:
let
  skills = ../../../.claude/skills;
  # Gemini's quota is small, so only the Claude Code orchestrator calls it. FreeHand gets the freehand skill so that it can orchestrate other FreeHand runs.
  claudeOnly = [ "gemini" ];
  shared = lib.filterAttrs
    (name: type: type == "directory" && !lib.elem name claudeOnly
      && builtins.pathExists (skills + "/${name}/SKILL.md"))
    (builtins.readDir skills);
in
{
  # Link the live tree, not a store copy, so that skill edits apply without a switch.
  home.file = lib.mapAttrs'
    (name: _: lib.nameValuePair ".agents/skills/${name}" {
      source = config.lib.file.mkOutOfStoreSymlink "${config.home.homeDirectory}/.claude/skills/${name}";
    })
    shared;
}
