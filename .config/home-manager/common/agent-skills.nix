{ config, lib, ... }:
let
  skills = ../../../.claude/skills;
  # The advisor skills stay with the Claude Code orchestrator, so that FreeHand and agy do not call themselves.
  claudeOnly = [ "freehand" "gemini" ];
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
