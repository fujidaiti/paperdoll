# Principles of external quality

This document lays out principles for the external quality of code, that is, how
to write code that behaves correctly and securely for its users. It covers bugs,
regressions, and security concerns. Maintainability and code style are out of
scope.

## Focus on realistic failures

Address a problem only when you can describe the concrete input, state, or
sequence of operations that causes it, and its effect on users or data. Do not
add handling for cases that cannot occur.

Weigh the likelihood against the damage. A rare, harmless failure can be left as
it is, but data loss, data corruption, and security issues must be addressed
even if they are rare.

## Fix the cause, not the symptom

Find out why an invalid state occurs, and prevent it there. Do not hide it with
a null check, a retry, or a default value at the place where it surfaces.

## Do not hide errors

Handle an error only where you can recover from it or report it to the user.
Otherwise, pass it to the caller. Never discard an error silently or replace it
with a result that looks like a success.

## Preserve existing behavior

Before changing shared code, an API, or a DB schema, check everything that
depends on it. Client apps that are already installed and data that is already
stored must keep working, unless breaking them is a requirement of the task.

## Do not trust external input

Validate input where it enters the system, and trust it after that. The server
must enforce authentication, authorization, and validation by itself, because
checks in the client can be bypassed. Being authenticated is not enough: also
check that the user is allowed to access the specific resource.

## Expose as little as possible

Grant only the permissions that are needed, and return only the data that the
caller needs. Never put secrets or personal data in source code, logs, or error
messages.
