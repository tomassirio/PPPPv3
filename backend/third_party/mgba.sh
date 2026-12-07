#!/bin/sh
# Builds libmgba (GBA core only, static, no frontends) into backend/.mgba, which emu's cgo flags
# point at. Pinned tag and checksum; a no-op once built. Needs curl, cmake and a C compiler.
set -eu
version=0.10.5
sha256=91d6fbd32abcbdf030d58d3f562de25ebbc9d56040d513ff8e5c19bee9dacf14
out=$(cd "$(dirname "$0")/.." && pwd)/.mgba
[ -f "$out/lib/libmgba.a" ] && exit 0

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -fsSL "https://github.com/mgba-emu/mgba/archive/refs/tags/$version.tar.gz" -o "$work/mgba.tgz"
if command -v sha256sum >/dev/null; then sum=sha256sum; else sum="shasum -a 256"; fi
echo "$sha256  $work/mgba.tgz" | $sum -c -
tar xzf "$work/mgba.tgz" -C "$work"

off=""
for f in BUILD_SHARED BUILD_QT BUILD_SDL BUILD_GL BUILD_GLES2 BUILD_GLES3 BUILD_LIBRETRO BUILD_PERF \
	BUILD_TEST BUILD_SUITE BUILD_UPDATER BUILD_EXAMPLE BUILD_LTO M_CORE_GB ENABLE_SCRIPTING \
	USE_FFMPEG USE_ZLIB USE_MINIZIP USE_PNG USE_LIBZIP USE_SQLITE3 USE_ELF USE_LZMA USE_EDITLINE \
	USE_EPOXY USE_DEBUGGERS USE_GDB_STUB USE_DISCORD_RPC USE_LUA; do
	off="$off -D$f=OFF"
done
# shellcheck disable=SC2086
# CMAKE_POLICY_VERSION_MINIMUM: mGBA 0.10 declares an old cmake_minimum_required that CMake 4 refuses.
cmake -S "$work/mgba-$version" -B "$work/build" -DCMAKE_BUILD_TYPE=Release -DBUILD_STATIC=ON \
	-DCMAKE_POLICY_VERSION_MINIMUM=3.5 \
	-DCMAKE_POSITION_INDEPENDENT_CODE=ON -DCMAKE_INSTALL_PREFIX="$out" -DCMAKE_INSTALL_LIBDIR=lib $off >/dev/null
cmake --build "$work/build" -j "$(nproc 2>/dev/null || sysctl -n hw.ncpu)" >/dev/null
cmake --install "$work/build" >/dev/null
echo "libmgba $version in $out"
