#!/bin/bash
# Brings a Mac back to its owner's setup. Run it with the one line on the page above; running it again is always safe.
# It holds nothing private: everything else comes from a private place that opens only after its owner signs in.
main() {
  OWNER=roylevi6-ux; REPO=claude-config; HERE="$HOME/.claude"; LOG="$HOME/Library/Logs/mac-restore.log"; BREW=/opt/homebrew/bin/brew
  mkdir -p "$HOME/Library/Logs"; echo "== $(date)" >>"$LOG"; printf '\033]0;Restoring this Mac\007\033[8;46;120t'   # title, and a window big enough to read
  trap 'echo; stop "You stopped it." "Paste the same line again whenever you like; it carries on from here."' INT
  caffeinate -i -w $$ &                                   # don't fall asleep half way

  echo; echo "Restoring this Mac. First a quick look; nothing is changed yet."
  [ "$(id -u)" != 0 ] || stop "This was started as the system administrator." "Open a normal Terminal window and paste the line again."
  [ "$(uname -m)" = arm64 ] || stop "This Mac has an Intel chip, and this only supports Apple chips." "Use a Mac with an Apple chip."
  [ "$(sw_vers -productVersion | cut -d. -f1)" -ge 15 ] || stop "This macOS is too old." "Update it in System Settings > General > Software Update, then paste the line again."
  [ "$(id -un)" = roylevi ] || stop "This Mac user is called $(id -un), and the saved setup only fits the user roylevi." \
    "In System Settings > Users & Groups, add an administrator with the account name roylevi. Log in as that user and paste the line again."
  ORG="This Mac still belongs to an organisation. It was not released." BACK="Stop here and give it back to their IT. Ask them to release it in Apple Business and remove it from their device management."
  case $(profiles status -type enrollment 2>&1) in *": Yes"*) stop "$ORG" "$BACK" ;; *"Enrolled via DEP: No"*"MDM enrollment: No"*) ;;
    *) stop "Could not check whether this Mac was released." "Check the Wi-Fi, then paste the line again." ;; esac
  [ "$(defaults read com.apple.finder FXICloudDriveDocuments 2>/dev/null)" != 1 ] || stop "iCloud is copying this Mac's Documents folder, and that would mix with your projects." \
    "In System Settings > your name > iCloud > Drive, switch off Desktop & Documents Folders. Then paste the line again."
  if [ ! -x "$BREW" ]; then   # only the first run installs a lot
    id -Gn | grep -qw admin || stop "Your user can't install apps on this Mac." "In System Settings > Users & Groups, make this user an administrator. Then paste the line again."
    [ "$(df -g "$HOME" | awk 'NR==2 {print $4}')" -ge 60 ] || stop "There is less than 60 GB of free space." "Free some space, then paste the line again."
  fi
  for site in https://github.com https://raw.githubusercontent.com https://formulae.brew.sh; do
    curl -sSL -m 20 -o /dev/null "$site" 2>>"$LOG" || stop "This Mac can't reach $site." "Check the Wi-Fi, then paste the line again."
  done
  ok "This Mac is yours and ready"

  if [ ! -x "$BREW" ]; then
    echo; echo "Type this Mac's password and press Enter. Nothing shows while you type; that's normal."
    sudo -v || stop "The password didn't work." "Paste the line again and retry."
    while sleep 50; do kill -0 $$ 2>/dev/null && sudo -n -v || exit; done 2>/dev/null &
    KEEP=$!; disown                                       # so that stopping it later prints nothing
    # Asks Apple itself: a Mac that was set up without Wi-Fi looks free until it gets this answer.
    case $(sudo profiles show -type enrollment 2>&1 | tee -a "$LOG") in *OrganizationName*|*ConfigurationURL*) stop "$ORG" "$BACK" ;; *"not DEP enabled"*) ;;
      *) echo "  -  Apple didn't answer whether this Mac was released. What counts: no \"Remote Management\" screen appeared while you set it up on Wi-Fi."
         read -rp "     None appeared? Press Enter to go on. It did? Press Control-C and give the Mac back to IT. " _ ;; esac
    sudo pmset -c sleep 0 >>"$LOG" 2>&1                  # stay awake while plugged in; battery and screen keep their own settings
    echo "Installing Homebrew, the app installer. It takes 3 to 15 minutes, with a dot every 10 seconds."
    waiting; NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)" </dev/null >>"$LOG" 2>&1
    waited; kill "$KEEP" 2>/dev/null; sudo -k
    [ -x "$BREW" ] || stop "Homebrew didn't install." "Paste the line again. If it stops here twice, send a photo of this window to Claude on your phone."
  fi
  eval "$("$BREW" shellenv)"; export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ENV_HINTS=1
  need=; for t in gh age zstd jq; do [ -x "/opt/homebrew/bin/$t" ] || need="$need $t"; done
  [ -z "$need" ] || { waiting; brew install $need </dev/null >>"$LOG" 2>&1; waited; }
  for t in $need; do [ -x "/opt/homebrew/bin/$t" ] || stop "The tool $t didn't install." "Check the Wi-Fi, then paste the line again."; done
  ok "Homebrew is ready"; [ -z "${RESTORE_TEST:-}" ] || export PATH="$RESTORE_TEST:$PATH"   # rehearsals put stand-in accounts here

  if ! who=$(gh api user -q .login 2>>"$LOG"); then
    echo; echo "Sign in to GitHub. The code below is already copied: press Enter, and paste it on the page that opens (Command and V)."
    gh auth setup-git -h github.com --force 2>>"$LOG"; gh auth login -h github.com -p https -w
    who=$(gh api user -q .login 2>>"$LOG") || stop "GitHub isn't signed in." "Paste the line again and finish the sign-in in the browser."
  fi
  [ "$who" = "$OWNER" ] || { gh auth logout -h github.com -u "$who"; stop "That is the GitHub account $who, not $OWNER. It was signed out again." "Paste the line again and sign in as $OWNER."; }
  ok "GitHub is signed in"

  if [ -d "$HERE/.git" ]; then git -C "$HERE" pull -q --ff-only >>"$LOG" 2>&1     # the newest version if it fits, else the one here
  else
    rm -rf "$HERE.part"; gh repo clone "$OWNER/$REPO" "$HERE.part" -- -q 2>>"$LOG" || stop "The setup didn't download." "Check the Wi-Fi, then paste the line again."
    if [ -e "$HERE" ]; then
      ! pgrep -xq claude || stop "Claude is open." "Quit Claude and Orca, then paste the line again."
      old="$HERE.before-$(date +%F-%H%M%S)"; mv "$HERE" "$old" || stop "The folder $HERE could not be moved aside." "Restart the Mac and paste the line again."
      echo "  -  Claude was opened here before. What it saved is kept in $old"
    fi
    mv "$HERE.part" "$HERE"
  fi
  ok "Your setup is here"
  exec /bin/bash "$HERE/rebuild/restore.sh"
}
ok()      { echo "  ✓  $1"; }
stop()    { waited; echo; echo "STOPPED: $1"; echo "WHAT TO DO: $2"; echo "Nothing is broken, and what is already done stays done."; exit 1; }
waiting() { printf '  …  '; while sleep 10; do kill -0 $$ 2>/dev/null || exit; printf .; done & DOTS=$!; disown; }   # the work stays in front, so Control-C reaches it
waited()  { [ -z "${DOTS:-}" ] || { kill "$DOTS" 2>/dev/null; DOTS=; echo; }; }
main "$@"
