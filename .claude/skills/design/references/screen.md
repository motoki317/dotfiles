# Screens

**Build the screen from what the user does, in the order in which they do it, with the components that the product already has.**

## Structure

- Write the user's steps first. Menu, columns, sections, and fields follow that order, and dates follow time. The first form takes all that a later step needs.
- The data picks the view: a board for states that exclude each other, a tree for a hierarchy, a table to compare attributes.
- Keep one place for one task, on the same spot of each screen. A name links to its own record, and saving leads to the next work. A list row opens the page where the user acts, and the action stands there, not in the row.
- Put the action where the need shows, such as the edit button beside the missing field, unless the product has a fixed place for it. Routine actions stay visible. The "…" menu holds only rare ones.
- The same page always has the same form. Do not switch it by data or role (a hidden "mode"). Disable only the action that would be wrong now, and show beside it what is missing. A tooltip alone is not seen. Fields that depend on a choice follow directly below it.
- Mark state from the data, not from the page that is open: ✓, ✗, or a gray "not needed", each clearly different.
- Nothing moves, closes, reloads, or resets unless the user asked for it: rows, zoom, scroll, open parts, input. A limit holds during a drag, not after it.
- An action answers at once and shows whether it runs, is done, or failed. Before a step with a large effect, show exactly what it hits.
- A control does what it looks like, only to its own block, and its whole visible area reacts. A click on a shown tag or step filters by it.

## Groups

- The border of a group is the strongest line in its area. No stripe or line of another grouping runs across it. Each group carries its own heading beside its content.
- Do not put a frame inside a frame. Do not squeeze controls into a title row: give them a section.
- Two groups under each other need a clear gap or line, larger than the gap from a heading to its content.
- The parent sets the gap between sections once.

## Fields and words

- A label stands above its field and says exactly which thing it is, and whether it is a step, a state, or an event. A placeholder is no label. Each value has its name, and its unit is the one that the user thinks in (seconds, not milliseconds; two or three digits).
- A field is as wide as its value. Reuse the product's date, number, and upload fields, and the plainest one that does the job. Count the actions for the usual entry.
- Offer few choices side by side as one flat radio group, with none selected at first instead of a choice for "unset". If "none" is a real answer, such as no limit in a filter, it is one of the choices. The screen shows when an answer is complete: a button that finishes it, or a sign that it is saved.
- Mark only the exception: no `*` when all fields are required.
- A button names its result. A destructive one is red and looks different from the main one. One main action is colored.
- Use the user's words, short, one word for one concept on all screens. A message appears only in the state in which it holds. Show no internals (IDs, retries, migrations). An error says what to do next, in a toast that stays, and does not move the layout. Notify only when the reader must act. Empty, missing, zero, and failed look different, and an empty state names what is missing.

## Color

In a tool for work: neutral text and plain cards. Color marks only a judgment, the main action, or what is late or due soon. No count badges, colored cards, or pills for what the list already shows.
