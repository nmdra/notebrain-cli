---
name: link-review
description: Suggest missing links between related vault notes without modifying them.
---

# Review possible links

Start from the source note's exact slug. Read it with `notebrain_get` and
inspect its existing links with `notebrain_connections`. Use
`notebrain_hidden` with `include_linked: false` to find unlinked candidates.

Read a candidate before recommending it: shared vocabulary alone is not a
reason to link. Return the source passage, the proposed target slug, and a
short explanation of what that link would add. These are suggestions, not
edits to the vault.
