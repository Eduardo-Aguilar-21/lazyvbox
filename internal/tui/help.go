package tui

const helpText = `Navigation
  ↑/k and ↓/j move selection
  g/G jump to first or last VM
  Enter toggles detail focus

Actions
  s start headless
  a request ACPI shutdown
  x force power off
  r reset
  p pause
  u resume
  v save state
  R refresh now

Search
  / filter by name, UUID, OS, state or group
  Esc clears or closes search

Confirmations
  y confirms
  n or Esc cancels
  Enter never confirms destructive actions

States
  Running, Powered Off, Paused, Saved, Aborted, Transition, Inaccessible, Unknown

CLI
  --refresh 5s --timeout 20s --vboxmanage /path/to/VBoxManage --ascii --no-color --debug

Warning
  poweroff and reset can lose data or corrupt filesystems inside the guest.`
