#!/bin/sh

set -eu
export LC_ALL=C

binary=$1
uid=$(id -u)
gid=$(id -g)
if [ "$(uname -s)" != FreeBSD ] || [ "$uid" -eq 0 ]; then
    echo "Run this check as an ordinary user in the FreeBSD CI guest" >&2
    exit 1
fi

work=$(mktemp -d)
mountpoint="$work/mnt"
device=
mounted=no
cleanup() {
    if [ "$mounted" = yes ]; then
        sudo umount "$mountpoint"
    fi
    if [ -n "$device" ]; then
        sudo mdconfig -d -u "${device#md}"
    fi
    rm -f "$work/expected" "$work/actual" "$work/report" "$work/error" "$work/after"
    rmdir "$mountpoint" "$work"
}
mkdir "$mountpoint"
trap cleanup EXIT

expect_failure() {
    target=$1
    reason=$2
    status=0
    "$binary" "$target" >"$work/report" 2>"$work/error" || status=$?
    cat "$work/error" >&2
    test "$status" -eq 1
    test ! -s "$work/report"
    grep -Fq "$target" "$work/error"
    grep -Fq "$reason" "$work/error"
}

device=$(sudo mdconfig -a -t swap -s 64m)
sudo newfs "/dev/$device"
sudo mount -t ufs "/dev/$device" "$mountpoint"
mounted=yes
sudo install -m 644 /dev/null "$mountpoint/plain"
expect_failure "$mountpoint/plain" "read NFSv4 ACL"

sudo umount "$mountpoint"
mounted=no
sudo tunefs -N enable "/dev/$device"
sudo mount -t ufs "/dev/$device" "$mountpoint"
mounted=yes

sudo install -d -o "$uid" -g "$gid" -m 750 "$mountpoint/fixtures"
directory="$mountpoint/fixtures"
setfacl -a 0 "user:$uid:rx:fd:allow,group:424242:w::deny" "$directory"
touch "$directory/file"

for target in "$directory" "$directory/file"; do
    before=$(stat -f '%u:%g' "$target")
    getfacl -nq "$target" >"$work/expected"
    "$binary" "$target" >"$work/report"
    grep -Fx "Owner: $(id -un) (UID $uid)" "$work/report"
    grep -Fx "Group: $(id -gn) (GID $gid)" "$work/report"
    sed '1,3d' "$work/report" | cut -f1 | sed '
        s/^OWNER@/owner@/
        s/^GROUP@/group@/
        s/^EVERYONE@/everyone@/
    ' >"$work/actual"
    sed -e 's/^[[:space:]]*//' -e '/^$/d' "$work/expected" >"$work/after"
    diff -u "$work/after" "$work/actual"
    getfacl -nq "$target" >"$work/after"
    diff -u "$work/expected" "$work/after"
    test "$(stat -f '%u:%g' "$target")" = "$before"
done

getfacl -nq "$directory" >"$work/expected"
sed 's/^[[:space:]]*//' "$work/expected" >"$work/actual"
grep -Eq "^user:$uid:[^:]+:fd-----:allow" "$work/actual"
grep -Eq '^group:424242:[^:]+:-------:deny' "$work/actual"

expect_failure "$directory/missing" "no such file or directory"
sudo install -m 000 /dev/null "$directory/unreadable"
expect_failure "$directory/unreadable" "permission denied"
