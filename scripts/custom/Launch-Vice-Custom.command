#!/bin/bash
set -e
here="$(cd "$(dirname "$0")" && pwd)"
original="$HOME/Library/Application Support/Vice"
previous="$HOME/Library/Application Support/Vice-Capture-Home/Library/Application Support/Vice"
isolated_home="$HOME/Library/Application Support/Vice-Coordination-Home"
isolated="$isolated_home/Library/Application Support/Vice"
if [ ! -d "$isolated" ]; then
  mkdir -p "$(dirname "$isolated")"
  staging="$(mktemp -d "$(dirname "$isolated")/coordination-setup.XXXXXX")"
  mkdir -p "$staging/resources"
  if [ -d "$previous/resources" ]; then original="$previous"; fi
  if [ -d "$original/resources" ]; then ditto "$original/resources" "$staging/resources"; fi
  if [ -f "$original/config.json" ]; then cp "$original/config.json" "$staging/config.json"; fi
  ditto "$here/source-resources" "$staging/resources"
  mv "$staging" "$isolated"
fi
overlay="$HOME/Documents/VICE-Custom"
if [ "$#" -eq 0 ] && [ -d "$overlay" ]; then set -- -overlay "$overlay"; fi
export HOME="$isolated_home"
cd "$here"
exec "$here/Vice.app/Contents/MacOS/vice" "$@"
