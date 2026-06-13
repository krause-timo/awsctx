# awsctx

An interactive TUI for switching the active AWS SSO profile.

`awsctx` lists the profiles from your `~/.aws/config`, lets you pick one, ensures
you have a valid SSO session (logging in only if needed), and prints the chosen
profile name to stdout so a shell wrapper can export `AWS_PROFILE` in your
current shell.

## Requirements

- The [AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) on your `PATH` (used for `aws sso login` and the session check).
- Profiles configured for AWS SSO in `~/.aws/config`.

## Install

```sh
go install github.com/krause-timo/awsctx@latest
```

This puts the `awsctx` binary in your `$GOBIN` (usually `~/go/bin`); make sure
that directory is on your `PATH`.

## Shell setup (required)

A program cannot change its parent shell's environment, so `awsctx` prints the
chosen profile to stdout and relies on a shell function to export it. Add this
to your `~/.zshrc` (or `~/.bashrc`):

```sh
awsctx() {
  local profile
  profile="$(command awsctx "$@")" || return
  [ -n "$profile" ] && export AWS_PROFILE="$profile"
}
```

`command awsctx` runs the real binary (not the function), the TUI renders to
stderr so it stays visible, and only the selected profile name comes back on
stdout. If you quit the picker without choosing, nothing is exported.

Reload your shell (`exec $SHELL`) and run:

```sh
awsctx
```

Pick a profile and `AWS_PROFILE` is set in your current shell. Tools that read
the standard AWS credential chain — the AWS CLI, the SDKs, and Terraform — will
resolve credentials from your cached SSO token automatically.

## Controls

- **Type** to filter the list (no need to press `/` first).
- **↑ / ↓** move between profiles.
- **Enter** selects the highlighted profile.
- **Esc** clears the filter; **Ctrl-C** quits without choosing.

## Debugging

Pass `-debug` to write a log to `awsctx.log` in the current directory:

```sh
awsctx -debug
```

Without the flag, no log file is written.
