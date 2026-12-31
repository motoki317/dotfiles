# moto-wsの復旧

`/home`（NixOSの4TBのSSD）は、2台のディスクに別々にバックアップされます（[`backup.nix`](backup.nix)）。どちらか1台が残っていれば、戻せます。PCがオフだった場合は起動後に実行されます。戻せるのは、最後に実行された時点のデータです。

| バックアップ先 | 実行 | Lucioleのサイドバー | 場所 |
|---|---|---|---|
| HDD（`/mnt/d`） | 木曜5:30 | バックアップ（HDD） | `/mnt/backups/hdd` |
| 1TBのSSD（`/mnt/ssd`） | 月曜5:30 | バックアップ（SSD） | `/mnt/backups/ssd` |

## ファイルを戻す

1. Lucioleのサイドバーから「バックアップ（HDD）」か「バックアップ（SSD）」を開きます。
2. 戻したい日時のフォルダーを開きます。最初に開くときは、10〜25秒かかります。名前が`.failed`で終わるものは使いません。
3. `moto`の下に、その時点のホームがそのまま入っています。戻したいファイルをコピーして、元の場所に貼り付けます。そこに同じ名前のファイルが残っていれば、先にその名前を変えます。

バックアップは読み取り専用なので、開いて操作しても、中身が変わったり消えたりすることはありません。含まれないもの: ごみ箱、キャッシュ、Steamのゲーム本体、Unityエディター。

## HDDか1TBのSSDを交換する

どちらが壊れても、NixOSは起動します。コマンドはrootで実行します（`sudo -i`）。＜＞は括弧ごと自分の値に置き換えます。

1. 電源を切って交換し、起動したら、型番と容量から新しいディスクの`ID-LINK`を控えます。
   ```sh
   lsblk -do NAME,SIZE,MODEL,SERIAL,ID-LINK
   ```
2. 交換したディスクに合う行を、1つだけ実行します。
   ```sh
   name=hdd label=data dir=/mnt/d    # HDDの場合
   name=ssd label=ssd  dir=/mnt/ssd  # 1TBのSSDの場合
   ```
3. フォーマットして、`/home`のバックアップを新しく始めます。
   ```sh
   mkfs.btrfs -L $label /dev/disk/by-id/＜新しいディスクのID-LINK＞ &&
   udevadm wait --timeout=30 /dev/disk/by-label/$label && mount $dir && chown moto:users $dir &&
   mkdir $dir/backups && mkdir -m 700 $dir/backups/moto-ws &&
   btrfs subvolume create $dir/backups/moto-ws/repo && borg-job-home-$name init --encryption none &&
   systemctl start borgbackup-job-home-$name
   ```

`mkfs.btrfs`が「appears to contain an existing filesystem」などのエラーで止まったら、そのディスクには中身があります。選んだディスクが正しいか見直します。

## NixOSが起動しない

1. 起動中にF8を押し、いつものSN8100を選びます。起動メニューで1つ前の世代を選びます。
2. 起動しなければ、KIOXIAのUSBメモリを挿してF8を押し、`UEFI`と付くUSBを選びます。`Installer GNOME (Linux LTS)`で起動し、ターミナルでホームを開きます。

   ```sh
   sudo mount -o ro,subvol=@home /dev/disk/by-partlabel/disk-main-root /mnt
   ls /mnt/moto
   ```
3. ホームも壊れていたら、[NixOSを入れ直す](#nixosを入れ直す)。

## NixOSを入れ直す

4TBのSSD（マザーボードのいちばん下、M.2_3）が壊れたら、新しいSSDに交換し、KIOXIAのUSBメモリから再インストールします。`/home`はHDDか1TBのSSDのバックアップから戻します。フォーマットされるのは手順4で指定したSSDだけです。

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
6. 2台を読み取り専用でマウントし、それぞれの一覧を表示します。片方が壊れていてエラーになったら、もう片方だけで進めます。
   ```sh
   mount --mkdir -o ro LABEL=data /mnt/nixos/mnt/d
   mount --mkdir -o ro LABEL=ssd /mnt/nixos/mnt/ssd
   nixos-enter --root /mnt/nixos -c 'BORG_BASE_DIR=/tmp/borg borg-job-home-hdd --bypass-lock list /mnt/d/backups/moto-ws/view'
   nixos-enter --root /mnt/nixos -c 'BORG_BASE_DIR=/tmp/borg borg-job-home-ssd --bypass-lock list /mnt/ssd/backups/moto-ws/view'
   ```
   いちばん新しい行の左端にある名前を選びます。`.failed`で終わるものは選びません。
7. `/home`を戻します。最大1.3TBになるので、数時間かかるかもしれません。`name=`で始まる行は、選んだ名前があったディスクの行だけを実行します。
   ```sh
   name=hdd dir=/mnt/d    # HDD
   name=ssd dir=/mnt/ssd  # 1TBのSSD
   ```
   ```sh
   archive=＜選んだ名前＞
   nixos-enter --root /mnt/nixos -c "cd /home && BORG_BASE_DIR=/tmp/borg borg-job-home-$name --bypass-lock extract --numeric-ids --progress $dir/backups/moto-ws/view::$archive"
   ```
   エラーで終わったら、再起動せずに、もう片方のディスクか1つ前の名前で、もう一度実行します。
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

入れ直しの手順は、2026-12-31に仮想マシンと小さいバックアップで試しました。手順6と7のコマンドは2027-01-01に変え、このPCでファイル1つを取り出して試しました。全体を戻すこと、実機での入れ直しは試していません。
