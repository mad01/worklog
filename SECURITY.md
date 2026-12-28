# Security

worklog is a CLI and an MCP server that runs on one macOS machine. It keeps
its state in a local git store and reads the local Claude Code session
transcripts when you run `worklog scan`. The only network traffic is git
talking to the `remote.url` you set in its config; with no url it stays
offline. A bug that lets worklog read, change, or run more than its docs say
it should still counts as a security issue. So does anything that writes
outside the store or sends its content somewhere the docs don't name.

## Reporting a vulnerability

Use GitHub's private vulnerability reporting: open the Security tab of this
repository and choose "Report a vulnerability". That keeps the details out of
the public issue list until a fix has shipped.

Include the output of `worklog version -o json` and steps to reproduce. Leave
out store content you would not share.

## What to expect

This is a one-person project. Reports get an acknowledgement within a week.
Fixes ship as a normal release, with a line in the CHANGELOG.

## Supported versions

Only the latest release gets fixes. Releases are tagged `vX.Y.Z`.
