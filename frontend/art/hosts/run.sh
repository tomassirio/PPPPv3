#!/bin/sh
# Cuts the drawings into the parts the app animates. Run by hand after changing a drawing or a script:
# the output in src/lib/hosts/art is committed. Python 3.9 to 3.12, a minute or two.
set -e
cd "$(dirname "$0")"
# a .venv whose install failed is removed, so the next run does not trust it
[ -d .venv ] || { python3 -m venv .venv && .venv/bin/pip install -q -r requirements.txt; } || { rm -rf .venv; exit 1; }
rm -rf work && mkdir -p work/lay work/fin work/face && cp drawings/*.png work/
for step in cut touch cheer facepaint pack; do .venv/bin/python $step.py; done
