# Security Policy

## Reporting Vulnerabilities

If GitHub private vulnerability reporting is enabled for this repository, use that channel. Otherwise, open an issue with a minimal description and avoid publishing exploit details until a maintainer can respond.

Do not include unnecessary sensitive data in reports, including VM UUIDs, personal host paths, private VM names, full VirtualBox configuration files or private network settings.

Anonymized `VBoxManage` output is useful when it is relevant to the issue.

## Security Notes

LazyVBox executes `VBoxManage` directly with `exec.CommandContext` and separate arguments. It does not invoke a shell to run VirtualBox commands.

LazyVBox never calls `sudo` internally. It manages machines registered for the user running the process.

The `poweroff` and `reset` actions are destructive. They can lose guest data or corrupt guest filesystems, so LazyVBox requires explicit confirmation before running them.
