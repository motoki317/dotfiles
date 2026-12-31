# nixpkgs' sshd in place of Apple's, which has no ML-DSA keys. A nix-darwin module.
{ config, lib, pkgs, ... }:
let
  cfg = config.services.nixSshd;
  # With PAM, a login obeys "Allow access for" of Remote Login and joins the launchd domain of its user.
  # Only Apple's libpam loads Apple's PAM modules, and nixpkgs' SDK lacks it.
  openssh = ((import ../common/openssh.nix pkgs).override { withPAM = true; }).overrideAttrs {
    postFixup = ''
      install_name_tool -change ${pkgs.openpam}/lib/libpam.2.dylib /usr/lib/libpam.2.dylib $out/libexec/sshd-session
    '';
  };
  hostKey = "/etc/ssh/ssh_host_mldsa87_p384_key";
  sshdConfig = pkgs.writeText "sshd_config" ''
    HostKey ${hostKey}
    HostKey /etc/ssh/ssh_host_ed25519_key
    KexAlgorithms mlkem768x25519-sha256
    AuthenticationMethods publickey
    AuthorizedKeysFile .ssh/authorized_keys
    PermitRootLogin no
    UsePAM yes
    AcceptEnv LANG LC_*
    Subsystem sftp ${openssh}/libexec/sftp-server
  '';
  # macOS gives Full Disk Access to the program that launchd starts, by its path and content. sshd itself
  # changes with each update, so launchd starts this one, which never changes.
  launcher = "/usr/local/libexec/nix-sshd";
  launcherBuild = pkgs.runCommandCC "nix-sshd" { } ''
    $CC -x c -o $out - <<'EOF'
    #include <unistd.h>
    #define ETC "/run/current-system/etc/nix-sshd/"
    int main(void) { return execl(ETC "sshd", ETC "sshd", "-i", "-f", ETC "sshd_config", (char *)0); }
    EOF
  '';
in
{
  options.services.nixSshd.port = lib.mkOption {
    type = lib.types.port;
    default = 22;
    description = "On port 22 it replaces Apple's Remote Login. On another port, both run.";
  };
  config = {
    services.openssh.enable = lib.mkIf (cfg.port != 22) true;
    environment.etc."nix-sshd/sshd".source = "${openssh}/bin/sshd";
    environment.etc."nix-sshd/sshd_config".source = sshdConfig;
    system.activationScripts.extraActivation.text = ''
      if ! [ -s ${hostKey} ]; then
        ${openssh}/bin/ssh-keygen -q -t mldsa87-p384 -N "" -C "" -f ${hostKey}
      fi
      ${openssh}/bin/sshd -t -f ${sshdConfig}
      if ! [ -x ${launcher} ]; then
        mkdir -p ${dirOf launcher}
        install -o root -g wheel -m 755 ${launcherBuild} ${launcher}
      fi
    '';
    # Not services.openssh.enable = false, which frees the port only after this daemon has failed to take it.
    system.activationScripts.launchd.text = lib.mkIf (cfg.port == 22) (lib.mkBefore ''
      launchctl disable system/com.openssh.sshd
      launchctl bootout system/com.openssh.sshd 2> /dev/null || true
    '');
    # launchd holds the port and starts one sshd per connection, as it does for Apple's.
    launchd.daemons.sshd.serviceConfig = {
      ProgramArguments = [ launcher ];
      Sockets.Listeners.SockServiceName = toString cfg.port;
      inetdCompatibility.Wait = false;
      ProcessType = "Interactive";
    };
  };
}
