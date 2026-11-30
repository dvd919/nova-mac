#!/bin/bash
# Nova onto her Mac with one typed line, no USB stick (docs/MAC-SETUP.md,
# "The short way").
#
# On the Mac, logged in as the nova user, in Terminal:
#
#   curl -L raw.githubusercontent.com/dvd919/nova-mac/main/go | bash
#
# This file is the only public piece (npm run mac:publish copies it to the
# public repo dvd919/nova-mac). Nova's code stays in the private repo
# dvd919/nova. To fetch it the owner approves one code on GitHub, on their own
# phone or PC: nobody signs in to GitHub on this Mac, and the sign-in this
# script holds is thrown away before it ends, so Nova's Mac never keeps a key
# to the owner's GitHub.
#
# Then it hands over to packages/ops/macos/setup-mac.sh inside the fetched
# copy, which does everything else. Safe to run again: the same line later
# brings Nova's code up to date (one more code to approve).
#
# NOVA_SETUP_DRY=1 says what it would do and changes nothing.
# Run on a real Mac by .github/workflows/mac-verify.yml (all but the code
# approval itself); bash 3.2, the one macOS ships.

set -u

DRY="${NOVA_SETUP_DRY:-}"
REPO="${NOVA_HOME:-$HOME/nova}"
SLUG="dvd919/nova"
# Piped from curl, stdin is the script itself: questions go to the keyboard.
TTY=/dev/tty
# Homebrew (since 2026) shows its plan and waits for a y before it installs
# anything that brings other packages along: this setup has already been
# asked for, so it does not ask again.
export HOMEBREW_NO_ASK=1

step() { printf '\n== %s\n' "$*"; }
note() { printf '   %s\n' "$*"; }
run() {
  if [ -n "$DRY" ]; then note "would run: $*"; return 0; fi
  "$@"
}
GH=""
signout() {
  [ -n "$GH" ] && [ -z "$DRY" ] && "$GH" auth logout --hostname github.com >/dev/null 2>&1
  return 0
}
stop() {
  signout
  printf '\nSTOPPED: %s\n' "$*"
  exit 1
}

step "Checking this Mac"
if [ -z "$DRY" ]; then
  [ "$(uname -s)" = "Darwin" ] || stop "this is not a Mac. Run it on Nova's Mac."
  [ "$(id -u)" != "0" ] || stop "do not run this with sudo. Run it as the nova user; it asks for the password itself."
  id -Gn | tr ' ' '\n' | grep -qx admin || stop "the user $(id -un) is not an administrator. In System Settings > Users & Groups, make nova an administrator, then run this again."
  [ -r "$TTY" ] || stop "there is no keyboard to ask on. Run this in the Terminal app on the Mac."
fi
if [ -e "$REPO" ] && [ ! -d "$REPO/.git" ]; then
  stop "$REPO exists but is not Nova's code. Move it away, then run this again."
fi
note "Nova's folder will be $REPO"

step "Homebrew and the GitHub tool"
note "Type nova's password if it asks (nothing shows while you type)."
if [ -z "$DRY" ]; then
  sudo -v < "$TTY" || stop "the password was not accepted. Run this again."
fi
BREW=""
for b in /opt/homebrew/bin/brew /usr/local/bin/brew; do
  [ -x "$b" ] && BREW="$b" && break
done
if [ -z "$BREW" ]; then
  note "installing Homebrew (5 to 15 minutes, it brings Apple's developer tools)"
  if [ -z "$DRY" ]; then
    NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)" < "$TTY" \
      || stop "Homebrew did not install (is the Mac online?). Run this again."
    for b in /opt/homebrew/bin/brew /usr/local/bin/brew; do
      [ -x "$b" ] && BREW="$b" && break
    done
    [ -n "$BREW" ] || stop "Homebrew installed but brew was not found. Run this again."
  else
    note "would run: the Homebrew installer from brew.sh"
    BREW=brew
  fi
else
  note "Homebrew is already there"
fi
if [ -z "$DRY" ]; then
  eval "$("$BREW" shellenv)"
  "$BREW" list --formula gh >/dev/null 2>&1 || "$BREW" install gh \
    || stop "the GitHub tool did not install (is the Mac online?). Run this again."
  GH="$(dirname "$BREW")/gh"
  [ -x "$GH" ] || stop "the GitHub tool installed but was not found. Run this again."
  command -v git >/dev/null 2>&1 || stop "git is missing. Run this again."
else
  note "would run: brew install gh"
  GH=gh
fi

step "Fetching Nova (one code to approve)"
note "A code like ABCD-1234 shows below. On YOUR phone or PC (not on this Mac):"
note "  1. open github.com/login/device   2. type the code   3. press Authorize"
note "Nothing to press here on the Mac: it goes on by itself a few seconds after"
note "you authorize. No browser needs to open here."
trap 'signout' EXIT
trap 'stop "interrupted"' INT TERM
if [ -n "$DRY" ]; then
  note "would run: gh auth login (code approved on the owner's own device)"
elif [ -n "${GH_TOKEN:-}" ]; then
  # The unattended check on a rented Mac (.github/workflows/mac-verify.yml)
  # hands a token in: nobody is there to approve a code.
  note "a GitHub token was handed in (GH_TOKEN): no code to approve"
else
  # GH_BROWSER=true: nothing opens on the Mac, the code is approved elsewhere.
  # No keyboard for this one command (< /dev/null): with a keyboard the GitHub
  # tool shows the code and then waits for a Return before it starts listening
  # for the approval, so a code approved on the phone left the Mac sitting
  # silent (the owner's first real run, 2026-11-30). Without one it shows the
  # code and listens at once.
  GH_BROWSER=/usr/bin/true "$GH" auth login --hostname github.com --git-protocol https --web < /dev/null \
    || stop "the code was not approved in time. Run this again."
  note "approved"
fi
# git asks the GitHub tool for the sign-in for these commands only: nothing
# about GitHub is written into the Mac's git settings.
URL="https://github.com/$SLUG.git"
BRANCH="${NOVA_BRANCH:-main}"
fetch() { run git -c credential.helper= -c "credential.helper=!$GH auth git-credential" "$@"; }
if [ -d "$REPO/.git" ]; then
  note "bringing $REPO up to date"
  fetch -C "$REPO" pull -q --ff-only "$URL" "$BRANCH" \
    || note "Nova's code could not be updated (files were changed on the Mac?). Her old version still runs."
else
  note "copying Nova into $REPO (a few minutes, the lines below show how far it is)"
  fetch clone --progress -b "$BRANCH" "$URL" "$REPO" \
    || stop "Nova's code could not be fetched. Was the code approved with the GitHub account that owns $SLUG? Run this again."
  # The Mac keeps no address to pull from: the typed line is how she updates.
  run git -C "$REPO" remote remove origin
fi
signout
trap - EXIT
note "done, and the GitHub sign-in is gone from this Mac again"

step "Handing over to Nova's setup"
if [ -n "$DRY" ]; then
  note "would run: bash $REPO/packages/ops/macos/setup-mac.sh"
  exit 0
fi
exec /bin/bash "$REPO/packages/ops/macos/setup-mac.sh" < "$TTY"
