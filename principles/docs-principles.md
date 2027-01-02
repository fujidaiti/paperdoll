# How to write good documentation

There are several types of documents, and each type has a defined target
audience, purpose, content to write, and time to write it. The target audience
and purpose are especially important; always keep them in mind.

## Common rules

Do not write:

- General software development knowledge
- Explanations of 3rd-party tools, languages, or frameworks
- Justifications or the history of changes and decisions

## Design documents

A document written in natural language, independent of implementation details.
Unlike specifications, it focuses on only critical part of the target.

The target audience is PdMs who do not read code. They read it to understand the
whole system, such as system behavior, APIs, infrastructure configuration, DB
schemas, and deployment workflows, at an abstract layer.

Write:

- An overview of the whole picture
- Externally visible behavior: the flow of operations, what is displayed, and
  the results of operations.
- Externally observable contracts: the shape of API requests and responses,
  errors, and the shape of stored data.
- The core concepts, types, and schemas of the design, and the relationships
  between them
- Important algorithms and protocols

Do not write:

- Implementation details; the target audience does not read code
- Less-important and less-frequent cases

Styling:

- **Durability.** Avoid statements that become false after a refactoring, such
  as "this value is defined in N places". Put synchronization constraints in
  code comments, or remove the duplication. Document only facts from layers that
  change slowly.
- **Conclusions, not deliberation.** State decisions in the present tense.
- **Declarative style.** Cut preambles, bold lead sentences, metaphors,
  narrative tone, and self-reference ("this is deliberate").
- **Diagrams.** Keep a diagram only when the content is hard to read as prose,
  and do not repeat it in prose. Use Mermaid for diagrams with a named type
  (sequence, state, ER, etc…), otherwise use ASCII art for diagrams that fit no
  type.
- **Single home.** Each piece of information lives in exactly one document.
  Elsewhere, link to it. Collect links in reference style at the end of the
  section.
- **Structure.** First describe the rough overall picture, then explain each
  part in order. One heading per topic, with a few lines of overview at the top.
  Aim for 3 to 10 lines per section; beyond that, cut details or split the
  section.

## Interface specifications

Text that describes the interface of a module, such as OAS (Open API
Specification) descriptions or doc-comments of public functions. Manuals written
at the top of standalone scripts also fall into this category.

The target audience is engineers: people who understand the design documents and
turn them into implementations. They read it to understand how to use modules
created by other engineers and to integrate them into the modules they are
responsible for.

Write:

- Externally visible behavior
- Usage and caveats
- What cannot be inferred from the interface name or signature alone
- Details that design documents don't cover

Do not write:

- Things that would not affect users' decisions or usage even if they knew them
- Internal details of the module, or behavior unrelated to its external behavior
- Interfaces of other modules in distant layers. For example, do not mention
  public functions of an implementation module in an OAS description
- What the interface name or signature itself already says

## Code comments

Explanatory text tightly coupled with the code, such as doc-comments of private
functions or auxiliary comments interspersed in algorithm implementations. There
is no rule on length, but the best comment has no length.

The target audience is the maintainers of the module or script. They read it to
supplement information that cannot be gleaned from the code alone, such as the
intent at the time of implementation or non-intuitive behavior, or to get hints
for deciphering complex algorithms or lengthy procedures.

Write when:

- There is intent that cannot be read from the code, and it is not written in
  the interface specification either
- When explaining the code to someone, it would not get across without a
  natural-language supplement
- Adding the comment improves readability, e.g., one-line descriptions for steps
  of a long function

Don’t write when:

- An interface specification exists and the same content is already explained
  there
- The code itself speaks eloquently
- Adding the comment does not increase the amount of information
