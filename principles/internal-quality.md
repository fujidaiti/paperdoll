# Principles of internal quality

This document lays out principles for the internal quality of code, that is, how
to write maintainable and extensible code. It assumes that the overall approach
is already sound. It covers performance, style, and code organization, including
how to split files and structure directories. Potential bugs, regressions, and
security concerns are out of scope.

Examples may use file names such as `main.go` for illustration, but treat every
point as a universal principle, independent of any specific language or
framework.

## Less DRY

A little copying is better than a little dependency. Duplication is far cheaper
than the wrong abstraction.

DRY up procedures only when:

- they are shared at the specification level, such as business logic, or
- their implementation or review calls for extra care, or
- they need tests (or are worth testing), or
- extracting them brings a clear benefit and requires little to no
  parameterization.

## Prefer Concrete over Abstract

Don't introduce an abstraction unless you can point to a clear need or an
obvious benefit. If there is only one implementation, you don't need the
interface. If there is nothing to swap in, you don't need the dependency
injection. Abstraction adds verbosity and costs readability, so never reach for
it without a reason.

## Keep Scope Small

Split code by relatedness, not by role (e.g., domain, presentation) or by kind
(constants, paths). Keep related elements physically close together, and don't
split them apart until you actually have to. If two pieces of code change
together — that is, if they are tightly coupled — they belong in the same scope.
"The same scope" means the same control block, function, class, namespace,
package, file, directory, or module. A file like `feature/auth.go`, which groups
everything for one domain regardless of kind, is preferable to files distributed
into different locations, like `data/auth.go` and `domain/auth.go`.

The smaller the scope, the better. For example, if a constant is used in only
one function, define it inside that function. A well-commented long method is
better than one split into non-reusable supporting functions. If a helper
function is used only within one module, it belongs in `module/helper.go`, not
`common/helper.go`. Whatever the case, always pick the innermost scope
available.
