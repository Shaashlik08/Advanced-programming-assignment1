# AI usage

I used two AI tools (Gemini and Claude) in this assignment.

## What I did myself

- Wrote the initial version of the assignment code and set up the project structure and Git repository.
- Reviewed the code after my first commits, noticed readability issues and awkward phrasing, and updated it.
- Ran and tested all menus, including the checks from the checkpoint table (duplicate book ID, missing book, deposit of 0, withdrawal above the balance, 3-4-5 triangle).
- Ran `gofmt` and `go vet`, reviewed the final changes, and made the commits.

## Gemini

- Helped debug compilation and structure issues after the initial draft did not run cleanly (including package/file placement issues and wiring up missing menu entry points).
- Suggested fixes so the project could build and be committed.
- Drafted and polished `README.md` (formatting code blocks and clarifying wording).

## Claude (Anthropic)

- Helped improve readability and clean up the code after I felt the earlier version was poorly written, including removing unused imports/packages such as `strings`, `strconv`, and `errors`.
- Explained key Go concepts used in the project (interfaces, pointer receivers, maps and slices, type switch).
- Helped troubleshoot Git commands and errors.