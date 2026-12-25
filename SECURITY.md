# Security

Sopro is experimental software. It has had no security review and should not be used for anything that matters without one.

## Reporting a vulnerability

Please do not open a public issue. Use GitHub's private reporting: the **Security** tab of the repository, then **Report a vulnerability**. Include what is affected and how to reproduce it. This is a spare-time project, so there is no guaranteed response time.

Only the latest release receives fixes.

## What is in scope

- The framework packages and the `sopro` command, including `sopro serve` and `sopro dev`.
- The guarantee that data is rendered as text: no component sets HTML from a value.

## What is not

- `examples/api` is a backend for demonstrations and tests. It keeps one account with a fixed, public password, in memory, with no password hashing, attempt limiting or session expiry, and has endpoints that exist only for tests. Do not deploy it.
- `sopro dev` and `sopro serve` are development servers. They listen on `127.0.0.1` by default and are not meant to be exposed.
