#!/bin/sh
# Combine the upstream 26.70 changes with the pinned bedrocktool forks.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
git submodule update --init dragonfly gophertunnel
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

prepare() (
    mod=$1 owner=$2 base=$3 release=$4 fix=$5
    shift 5
    cd "$mod"
    patch="$tmp/$mod.patch"
    for rev in "$release" "$fix"; do
        if ! git cat-file -e "$rev^{commit}" 2>/dev/null; then
            git fetch --no-tags "https://github.com/$owner/$mod.git" "$rev"
        fi
    done
    # Files also changed by the fork are merged in the adjacent patch.
    git diff --binary "$base" "$release" -- . "$@" > "$patch"
    git diff --binary "$fix^" "$fix" >> "$patch"
    cat "$root/compat/$mod.patch" >> "$patch"
    if git apply --reverse --check "$patch" 2>/dev/null; then
        echo "$mod already prepared"
    else
        git apply --check "$patch"
        git apply "$patch"
    fi
)

prepare gophertunnel Sandertv 312cf3a12c0ec148d86a29e38f4dbf585e366974 \
    cd60f72a0082432c58772131becb78b4bfe57de1 dd47b582c155fb454ce8a747242a71c88b8502a7 \
    ':!.github' ':!minecraft/conn.go' ':!minecraft/dial.go' ':!minecraft/game_data.go' \
    ':!minecraft/listener.go' ':!minecraft/protocol/command.go' ':!minecraft/protocol/skin.go' ':!minecraft/resource/manifest.go' \
    ':!minecraft/resource/pack.go' ':!minecraft/service/gatherings/experience.go'
prepare dragonfly df-mc 0f9a3a5736267db60bf46e92d408f81be1de9a64 \
    9e625a7cfffd3c8046bbd39d47f2918509ecb27c 0c07324ab0b81a36fd4db54c55d3ed72ebc403cb \
    ':!go.mod' ':!go.sum' ':!server/conf.go' ':!server/listener.go' ':!server/server.go'
