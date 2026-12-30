model="WD_BLACK SN8100"
size=4000787030016
# The partition table has this GUID from the first write until the install is complete, so that a
# later run can tell an unfinished install from a disk with data.
unfinished=b03bc0ef-0be1-4992-a04f-2f429707abf3
windows=/mnt/c/Windows/System32

die() {
  echo "install: $*" >&2
  exit 1
}

windows_query() {
  "$windows/WindowsPowerShell/v1.0/powershell.exe" -NoProfile -Command "$1" | tr -d '\r'
}

windows_disk() {
  windows_query "Get-Disk | Where-Object { \$_.FriendlyName -like '$model*' -and \$_.Size -eq $size } |
    ForEach-Object { '\\\\.\\PHYSICALDRIVE' + \$_.Number }"
}

linux_disk() {
  local dir
  for dir in /sys/block/*; do
    [[ -r $dir/device/model && $(xargs < "$dir/device/model") == "$model"* ]] || continue
    (($(< "$dir/size") * 512 == size)) || continue
    echo "/dev/${dir##*/}"
  done
}

is_unfinished() {
  [[ $(blkid --probe --match-tag PTUUID --output value "$1") == "$unfinished" ]]
}

# errexit does not see a failed command inside [[ ]], so each probe gets its own assignment.
check_empty() {
  local disk=$1 mib=$((1024 * 1024)) bytes devices signatures
  bytes=$(blockdev --getsize64 "$disk")
  devices=$(lsblk -nro NAME "$disk")
  signatures=$(wipefs --no-act "$disk")
  [[ $devices == "${disk#/dev/}" ]] || die "$disk has partitions, maybe from a finished install, or is in use"
  [[ -z $signatures ]] || die "$disk has a file system or a partition table"
  # Windows writes a disk signature into bytes 440 to 443 of an empty disk.
  cmp --quiet --bytes=440 "$disk" /dev/zero || die "$disk has data at its start"
  cmp --quiet --bytes=$((1024 * mib - 444)) --ignore-initial=444:0 "$disk" /dev/zero || die "$disk has data at its start"
  cmp --quiet --bytes=$((16 * mib)) --ignore-initial=$((bytes - 16 * mib)):0 "$disk" /dev/zero || die "$disk has data at its end"
}

ask_login_password() {
  local first second
  while true; do
    IFS= read -rsp "New login password for $user: " first || die "no password"
    echo
    IFS= read -rsp "The same password again: " second || die "no password"
    echo
    [[ -n $first && $first == "$second" ]] && break
    echo "The passwords are empty or differ."
  done
  password_hash=$(mkpasswd --stdin <<< "$first")
}

unmount_all() {
  if mountpoint --quiet "$root"; then
    umount --recursive "$root"
  fi
  rm -f "$target"
}

install_on() {
  local disk=$1 home=/home/$user sw=/nix/var/nix/profiles/system/sw/bin file
  trap unmount_all EXIT
  trap 'exit 1' HUP TERM # so that bash waits for the running command before it unmounts
  # An unfinished install has partitions, whose old signatures would make disko keep their content.
  lsblk -nrpo NAME,TYPE "$disk" | awk '$2 == "part" { print $1 }' | xargs --no-run-if-empty wipefs --quiet --all
  sgdisk --clear --disk-guid="$unfinished" "$disk"
  udevadm settle
  ln -sfn "$disk" "$target"
  "$format_mount"

  nixos-install --root "$root" --system "$system" --no-channel-copy --no-root-passwd
  nixos-enter --root "$root" -- "$sw/chpasswd" --encrypted <<< "$user:$password_hash"
  mv --no-target-directory "$dotfiles" "$root$home"
  nixos-enter --root "$root" -- "$sw/chown" -R "$user:users" "$home"

  # The memory of this PC is under suspicion, so read everything back from the disk.
  echo "Comparing the installed files with their hashes..."
  sync
  echo 3 > /proc/sys/vm/drop_caches
  nix --extra-experimental-features nix-command store verify --all --no-trust --store "$root"
  for file in kernel initrd; do
    cmp "$system/$file" "$root"/boot/EFI/nixos/*-"$(basename "$(readlink "$system/$file")")".efi
  done
  cmp "$system/systemd/lib/systemd/boot/efi/systemd-bootx64.efi" "$root/boot/EFI/BOOT/BOOTX64.EFI"

  umount --recursive "$root"
  trap - EXIT
  rm "$target"
  sgdisk --disk-guid=R "$disk"
  sync
}

as_root() {
  local disk dotfiles password_hash mounts labels
  udevadm settle
  disk=$(linux_disk)
  [[ -b $disk ]] || die "Linux shows no single $model of $size bytes"
  ! mountpoint --quiet "$root" || die "$root is mounted by an earlier run"
  if is_unfinished "$disk"; then
    mounts=$(lsblk -nro MOUNTPOINTS "$disk" | xargs)
    [[ -z $mounts ]] || die "$disk is mounted: $mounts"
    echo "$disk holds an unfinished install. This run starts it again."
  else
    check_empty "$disk"
  fi
  labels=$(lsblk -nro PARTLABEL,PKNAME | awk -v disk="${disk#/dev/}" '/^disk-main-/ && $2 != disk')
  [[ -z $labels ]] || die "another disk has the partition names of this install"

  lsblk -o NAME,VENDOR,MODEL,SERIAL,SIZE "$disk"
  read -rp "Install NixOS on this disk? Type yes: " || die "no confirmation"
  [[ $REPLY == yes ]] || die "stopped before the first write"
  ask_login_password
  # Before the first write, because it needs the network.
  dotfiles=$(mktemp -d)
  git clone --quiet https://github.com/motoki317/dotfiles "$dotfiles"
  [[ -e $dotfiles/.config/niri/config.kdl ]] || die "the main branch on GitHub does not have the files of this system yet"

  install_on "$disk"
}

attach() {
  local i
  trap '' INT HUP TERM # an interruption here would leave the disk attached
  echo "Confirm the Windows prompt (UAC), which attaches $disk to WSL."
  windows_query "exit (Start-Process wsl.exe -Verb RunAs -Wait -PassThru -ArgumentList '--mount', '$disk', '--bare').ExitCode" ||
    die "the disk was not attached"
  # Linux finds the disk some time after wsl.exe returns.
  for ((i = 0; i < 30; i++)); do
    if [[ -n $(linux_disk) ]]; then
      trap - INT
      trap 'exit 1' HUP TERM
      return
    fi
    sleep 1
  done
  "$windows/wsl.exe" --unmount "$disk" || true
  die "Linux does not show the disk"
}

detach() {
  local device i
  trap '' INT HUP TERM
  device=$(linux_disk)
  [[ -n $device ]] || return 0
  # Reading the partition table again works only when nothing uses the disk. After a closed
  # terminal, the last process of the root part still writes its data back for some seconds.
  for ((i = 0; i < 120; i++)); do
    if sudo blockdev --rereadpt "$device" 2> /dev/null; then
      "$windows/wsl.exe" --unmount "$disk" > /dev/null || die "could not detach $disk from WSL"
      return
    fi
    sleep 1
  done
  die "$disk stays attached to WSL, because something still uses it"
}

# The argument is the start of Windows after which the memory passed its load test, because a pass
# counts only until the next restart.
as_user() {
  ((EUID != 0)) || die "run it without sudo"
  exec 9>> /tmp/install-moto-ws.lock
  flock --nonblock 9 || die "another run is active"
  local tested_boot=${1:?usage: install-moto-ws \"<start time of Windows, yyyy-MM-dd HH:mm>\"} boot
  boot=$(windows_query "(Get-CimInstance Win32_OperatingSystem).LastBootUpTime.ToString('yyyy-MM-dd HH:mm')")
  echo "Windows started at $boot."
  [[ $boot == "$tested_boot" ]] || die "the memory was tested after the start at $tested_boot. Test it again."
  disk=$(windows_disk)
  [[ $disk =~ ^\\\\\.\\PHYSICALDRIVE[0-9]+$ ]] || die "Windows shows no single $model of $size bytes"

  trap detach EXIT
  trap 'exit 1' HUP TERM # so that bash waits for the root part before it detaches the disk
  [[ -n $(linux_disk) ]] || attach
  # In its own mount namespace, because a service that starts during the install would otherwise
  # copy the mounts and hold the disk.
  sudo unshare --mount "$0" --as-root
  detach
  trap - EXIT
  echo "The install is complete, and the disk is detached from WSL."
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  if [[ ${1-} == --as-root ]]; then as_root; else as_user "$@"; fi
fi
