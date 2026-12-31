---
name: design
description: Design anything that people look at, and check it with the owner's eye before they see it. Load before you draw or change a web UI, a TUI, a slide, a document layout, a diagram, a map, a logo, a thumbnail, a sign, a 3D scene, a prop, a material, or light, and before you show or review a picture of one. Also for "looks off", "looks cheap", "AI slop", ダサい, 見づらい, 「デザインを見直して」.
---

# Design

**The design must explain itself: one idea decides the whole, and everything that the viewer sees follows from it.** What does not follow from it looks accidental or generated: a gap that differs from its neighbor, a sentence that explains a button, a new control beside a familiar one, a lamp that nobody would have put there. The owner rejects exactly these, also when the content is right.

## Five principles

1. **One idea leads.** Name what the viewer comes for: the task of a screen, the message of a picture, the setting of a place. It decides what is there, in which order, and what stands out most. Order things as the viewer works or walks through them; a list starts with what needs action first. Color and emphasis carry a meaning, and only one thing on a view shouts.
2. **Form explains, not text.** Position, grouping, icon, state, and behavior tell what a thing is and what one can do. A name is no explanation: a value, an icon, and a group keep theirs. Remove each sentence that explains the design: a hint under a field, a legend, a footnote, an invented story for a misplaced object. If something is then unclear, change its form. Text is the last resort.
3. **Only what serves the idea.** Each block has one job, and each fact appears once. Simplify means less, not hidden: remove what nobody needs, and put what few need behind one small named button. This holds for modes, settings, and shortcuts too. Before a redesign, list what people use and what the owner praised. Dropping one of these needs the owner's yes. After a removal, design what remains again as if it were new.
4. **One kind, one form.** Things with one job share component, size, color, place, wording, level of detail, and behavior, in the whole work and in its sister products. So look for the existing pattern before you draw, and use for each input and action the control that its users already know. A new pattern needs a reason that the owner accepts. A thing with another job gets another form. One part that is much better made than its neighbors is also a fault.
5. **Space and lines show what belongs together.** The gap inside a group is smaller than the gap between groups, and that is smaller than the outer margin. Margins are generous and equal, and controls leave the room to the content. Edges and centers sit on few shared lines. When space is short, remove content, never the margin.

## Before you draw

1. Write the one idea and the list of kinds (all titles, all room names, all buttons). Open the nearest existing screen, sign, or object of each kind, in the product or in real photos, and take its form, but only the data that the new purpose needs.
2. Settle one level before the next: idea → groups and order → layout in gray boxes with the real words → type → color → details. If the owner keeps correcting details, the fault is one level higher. Go back there and design it again.
3. Write the rules as numbers, and derive each coordinate from them in tokens or code. Inside an existing product, its tokens win over this table. The numbers are for drawing: a finished work that departs from one of them is wrong only if a viewer can see it.

| Rule | Start value |
|---|---|
| Spacing | One unit `u` and only `1 2 3 4 6 8 12 × u`. Screen: `u` = 4 px. Picture: `u` = 1 % of the short side |
| Outer margin of a picture, slide, or panel | ≥ 6 % of its short side, equal on all four sides |
| Gap between groups | ≥ 2 × the gap inside a group |
| Text to the edge of its box | ≥ 0.6 em above and below, ≥ 1 em left and right |
| Type | One family, at most 3 sizes, neighbors × 1.5 apart, at most 2 weights |
| Contrast | ≥ 4.5 : 1 for text, ≥ 3 : 1 for any other mark with a meaning. No pure bright color on black |
| Difference | None, or strong (size × 1.5). A small difference looks like a mistake |
| Stroke, corner | One stroke width for each kind. A nested corner has the outer radius minus the padding |

Then read each page that applies. A sign in a 3D scene needs two:

| Medium | Read |
|---|---|
| Web, app, TUI, panel in a virtual world | `$HOME/.claude/skills/design/references/screen.md` |
| Picture, map, logo, thumbnail, sign, lettering, diagram | `$HOME/.claude/skills/design/references/picture.md` |
| 3D place, object, material, light, avatar | `$HOME/.claude/skills/design/references/space.md` |
| Dashboard; chart; document text | `/grafana-dashboard`; `/dataviz`; `/tech-writing` |

## Check before the owner sees it

Most faults that the owner found passed because nobody had looked at the final picture for its looks. The checks had asked about content. So never skip these steps, also after a small repair:

1. **Measure as the author.** Dump the box of each element (`getBoundingClientRect`, `getBBox`, or the drawing code), compare it with your rules, and repair what departs from them.
2. **Look at the final render with real content,** at the size, distance, and device of the viewer: beside its nearest relative (the sister screen, the last accepted version, a photo of the real thing), then with all things of one kind side by side, then enlarged along each edge and joint. Try the longest name, the empty list, and the smallest visitor.
3. **Cover the text.** Delete each sentence that explains the design, and see whether the parts still say what they are.
4. **Ask eyes that did not make it.** Give a fresh agent the picture, its purpose, the size at which it is seen, its nearest relative, the stage of the work, and this skill, not your plan. Ask: "What looks accidental, unusual, generated, or in need of an explanation?" Praise from it proves nothing.

Weigh each finding at the viewer's size again, because an enlarged joint always looks bad:
- **A trial or draft** has one question. If the picture answers it, show it, and name the faults that you know.
- **A finished work** waits only for what misleads the viewer or what they notice without searching. Repair the rest silently.
- A wish for more light, decoration, color, or objects is no fault, unless the purpose fails without them.

A fault is a sample of its class: search the whole work for the class, repair the rule and not the spot, and check the joined result again.

## Show it to the owner

Show the whole real screen or scene, not a crop, a hand-made mock, or words, with invented, realistic data. For an open choice of taste, render two to four variants of the same place at the same scale, and recommend one. Ship exactly what was approved.
