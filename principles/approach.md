# Principles of approach

This document outlines three kinds of approaches to addressing issues, such as
adding or changing features and fixing problems. A fundamental approach
establishes or rethinks the core principles of a system, a reasonable approach
works within them, and a band-aid works around them.

Prefer a reasonable one over a band-aid, and consider a fundamental approach
when band-aids have piled up or when you are building something from the ground
up.

## Fundamental approaches

Consider a fundamental approach when one exists and it fits the scale of the
issues it addresses. An approach is fundamental when it can achieve multiple
goals or solve multiple problems with fewer rules and concepts than the
alternatives. Such an approach also generalizes well and can easily be extended
to cover future issues without changing its core principles. That generality,
however, should come from the issues you actually have, not from the ones you
imagine.

A fundamental approach addresses what the issues have in common, or their root
cause, rather than surface-level problems. It emerges from questioning things
you have taken for granted: "This is how it works, but does it really make sense
in the first place?" or "Is this problem really a problem?"

Note, however, that fundamental approaches are not necessarily simple. A system
cannot be simpler than the subject it models: if the subject has an exception,
so does the system. Rather, a fundamental approach reduces the complexity that
originates from the system itself, such as its architecture, interface design,
infrastructure, and external dependencies.

## Band-aids

Avoid band-aids whenever possible. They increase the complexity of the system by
adding rules and states that work only for a few minor issues. If you find that
you need several caveats to explain an approach to someone else, it is probably
a band-aid. However, handling an exception that is inherent in the subject is
not a band-aid.

## Reasonable approaches

Prefer a reasonable approach: one that addresses issues without changing core
principles or adding escape hatches. If the core of the system is based on a
fundamental approach, you should be able to address minor issues with reasonable
approaches. If you find yourself needing a lot of band-aids instead, that is a
sign that the system needs a fundamental approach.
