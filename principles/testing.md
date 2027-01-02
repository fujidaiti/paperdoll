# Principles of testing

- NEVER generate fixture in test code. Store them as static files.
- While sharing the same fixture with multiple test cases is fine, prefer
  duplicating fixtures over creating complex fixtures that covers all cases.
- Do not create helper functions without an explicit need. If there's only one
  call site for a helper, we don't need it.
- Do not bypass business logics as much as possible.
- "Redundant but explicit" is better than "short but implicit".
