#!/usr/bin/env bash
# Brings PPPPv1 and PPPPv2 into PPPPv3's Veterans: v2's Trainer Scores (the tag's tier), every v2 save
# (collections), v1's shared Red and v1's players. Safe to run again: each import replaces what it stored
# (a Pokémon gone from a save is dropped unless already withdrawn). Prints counts only, never emails.
# Plan and when to run it: CLAUDE.md, "Veterans import".
#
#   scripts/import-veterans.sh            # dry run: what it would read, nothing written
#   scripts/import-veterans.sh --yes      # import into prod
set -euo pipefail

V1_ARCHIVE=${V1_ARCHIVE:-$HOME/Workspace/Personal/PPPP/data/v1-archive-20261123}
K2=(kubectl --context turing -n ppppv2)
K3=(kubectl --context turing -n ppppv3)
BRAIN=ppppv3-brain-0

tmp=$(mktemp -d)
trap 'docker rm -f pppp-v1redis >/dev/null 2>&1 || true; rm -rf "$tmp"' EXIT

# v2's Trainer Scores, "email,score" per line, from v2's Redis (pibs:trainer:<email>, field score).
v2_scores() {
	"${K2[@]}" exec ppppv2-backend-redis-0 -- sh -c \
		'redis-cli --scan --pattern "pibs:trainer:*" | while read -r k; do echo "${k#pibs:trainer:},$(redis-cli hget "$k" score)"; done'
}

# v1's players: its archived Redis allowlist, read in a throwaway container.
v1_players() {
	mkdir "$tmp/v1r"
	tar -xzf "$V1_ARCHIVE/redis-data.tgz" -C "$tmp/v1r"
	docker run -d --rm --name pppp-v1redis -v "$tmp/v1r:/data" redis:7 redis-server --appendonly yes >/dev/null
	until docker exec pppp-v1redis redis-cli ping >/dev/null 2>&1; do sleep 1; done
	sleep 1 # the AOF loads after PING answers LOADING... then PONG
	docker exec pppp-v1redis redis-cli --raw hkeys allowlist
}

v2_saves() { "${K2[@]}" exec ppppv2-backend-0 -- tar -C /data/saves -cf - .; }

v2_scores >"$tmp/v2-scores.csv"
v1_players >"$tmp/v1-players.txt"
echo "v2 trainer scores: $(wc -l <"$tmp/v2-scores.csv")"
echo "v2 saves:          $("${K2[@]}" exec ppppv2-backend-0 -- sh -c 'ls /data/saves/*/*.sav | grep -c .')"
echo "v1 players:        $(wc -l <"$tmp/v1-players.txt")"
echo "v1 archive:        $V1_ARCHIVE/backend-data.tgz"

if [ "${1:-}" != --yes ]; then
	echo "dry run: nothing written. Again with --yes to import into prod."
	exit 0
fi

run() { "${K3[@]}" exec -i "$BRAIN" -- /pppp3 "$@"; }
run import-v2 - <"$tmp/v2-scores.csv"
run import-veterans-v1 - <"$V1_ARCHIVE/backend-data.tgz"
run import-veterans-v1 players - <"$tmp/v1-players.txt"
v2_saves | run import-veterans-v2 -
echo "done"
