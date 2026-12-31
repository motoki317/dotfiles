# moto-wsの復旧

`/home`は毎晩、HDD（`/mnt/d`）にバックアップされます（[`backup.nix`](backup.nix)）。＜＞は、括弧ごと自分の値に置き換えます。

## ファイルをバックアップから戻す

rootで実行します（`sudo -i`）。新しいフォルダーに取り出し、中身を確認してから元の場所へ移し、そのフォルダーを消します。

1. 一覧から、戻したい日の名前（左端）を選びます。
   ```sh
   borg-job-home list
   ```
2. 取り出します。最後の`moto/Documents`は、戻したいファイルかフォルダーです。省くと全部を取り出します（12-31の時点で、最大1.1TBの空きが要ります）。
   ```sh
   archive=＜選んだ名前＞
   restore=$(mktemp -d /home/restore.XXXX) && cd "$restore" && borg-job-home extract --numeric-ids --progress "::$archive" moto/Documents; pwd
   ```

## NixOSが起動しない

1. 起動中にF8を押し、いつものSN8100を選びます。起動メニューで1つ前の世代を選びます。
2. 起動しなければ、KIOXIAのUSBメモリを挿してF8を押し、`UEFI`と付くUSBを選びます。`Installer GNOME (Linux LTS)`で起動し、ターミナルでホームを開きます。

   ```sh
   sudo mount -o ro,subvol=@home /dev/disk/by-partlabel/disk-main-root /mnt
   ls /mnt/moto
   ```
3. ホームも壊れていたら、[NixOSを入れ直す](#nixosを入れ直す)。

## NixOSを入れ直す

4TBのSSD（マザーボードのいちばん下、M.2_3）が壊れたら、新しいSSDに交換し、KIOXIAのUSBメモリから再インストールします。`/home`はHDDのバックアップから戻します。フォーマットされるのは手順4で指定したSSDだけです。1TBのSSDやHDDが壊れても、NixOSは起動します。

1. LANケーブルとKIOXIAのUSBメモリをつなぎ、電源を入れてF8を連打し、「UEFI: KIOXIA」を選びます。デスクトップが出たらインストーラーのウィンドウを閉じ、Consoleを開きます。`passwd`で仮のパスワードを決め、`ip -4 a`でIPアドレスを確認します。キー配列はUSなので、仮のパスワードは英小文字と数字だけにします。
2. MacBookからそのIPアドレスへSSH接続します。`yes/no`には`yes`と答え、仮のパスワードを入力します。手順8までのコマンドは、すべてこの画面で実行します。接続が切れたら同じコマンドで接続し直し、切れた手順をもう一度実行します。
   ```sh
   caffeinate -i ssh -t -o UserKnownHostsFile=/dev/null nixos@＜IPアドレス＞ sudo -i
   ```
3. 型番、シリアル、容量から新しいSSDを見つけ、`ID-LINK`を控えます。
   ```sh
   lsblk -do NAME,SIZE,MODEL,SERIAL,ID-LINK
   ```
4. 新しいSSDをインストール先に指定します。
   ```sh
   disk=/dev/disk/by-id/＜新しいSSDのID-LINK＞
   ! ls /dev/disk/by-partlabel | grep disk-main && [ "$(wipefs --no-act "$disk"; echo $?)" = 0 ] && ln -s "$disk" /dev/nixos-install-target && echo OK
   ```
   `OK`が出なければ、先へ進まずに原因を直し、もう一度実行します。
   - `disk-main-`で始まる名前が出た: 古いSSDがつながったままです。電源を切って外し、手順1からやり直します。
   - `File exists`と出た: インストール先は指定済みです。`ls -l /dev/nixos-install-target`が新しいSSDを指していれば、先へ進みます。
   - 何も出ない: 新しいSSDに中身があります。`lsblk "$disk"`で中身を見て、消してよいときだけ`blkdiscard --force "$disk"`で消します。
   - そのほかのエラー: `$disk`の値が正しいか見直します。
5. フォーマットしてインストールし、最後に`moto`のログインパスワードを決めます。Blenderをここでコンパイルするので、1時間以上かかります。途中で失敗したら、同じコマンドをもう一度実行します。
   ```sh
   export NIX_CONFIG='experimental-features = nix-command flakes'
   flake='github:motoki317/dotfiles?dir=.config/home-manager'
   nix run "$flake#nixosConfigurations.moto-ws.config.system.build.formatMount" &&
   nixos-install --root /mnt/nixos --flake "$flake#moto-ws" --no-root-passwd --no-channel-copy &&
   nixos-enter --root /mnt/nixos -c 'passwd moto'
   ```
6. HDDを読み取り専用でマウントしてバックアップの一覧を表示し、いちばん下の行の左端にある名前を選びます。`.failed`で終わるものは選びません。
   ```sh
   mount --mkdir -o ro LABEL=data /mnt/nixos/mnt/d
   nixos-enter --root /mnt/nixos -c 'borg-job-home --bypass-lock list'
   ```
7. `/home`を戻します。最大1.1TBになるので、数時間かかるかもしれません。
   ```sh
   archive=＜選んだ名前＞
   nixos-enter --root /mnt/nixos -c "cd /home && borg-job-home --bypass-lock extract --numeric-ids --progress ::$archive"
   ```
8. 再起動し、画面が消えたらUSBメモリを抜きます。起動しなければ、F8を押して新しいSSDを選びます。
   ```sh
   umount --recursive /mnt/nixos && reboot
   ```
9. PCにログインして動作を確認します。`systemctl --failed`で`0 loaded units`、`timedatectl`で`synchronized: yes`が出れば正常です。時計は、ネットワークにつながると1分ほどで合います。`sudo tailscale up`で表示されるURLを開き、Tailscaleにログインします。
   ```sh
   systemctl --failed
   timedatectl
   sudo tailscale up
   ```

- バックアップに含まれないものは入れ直します: Steamのゲーム本体、Unityエディター、Claude Code、Codex、Bluetoothのペアリング。
- MacBookからのSSHがホスト鍵の違いで止まったら、MacBookで`ssh-keygen -R moto-ws.local`を実行します。

この手順は、2026-12-31に仮想マシンと小さいバックアップで試しました。全体を戻すこと、実機での入れ直しは試していません。
