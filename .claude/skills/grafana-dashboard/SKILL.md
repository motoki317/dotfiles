---
name: grafana-dashboard
description: Design rules and a render-and-look check for Grafana dashboards. Use when you create or edit a Grafana dashboard or panel, including dashboard JSON (classic `panels` or v2 `elements`), provisioned dashboard files, or a request to make a dashboard easier to read.
---

# Grafana dashboard

Load `/dataviz` first. It owns chart form, palettes, and mark specs, and this skill adds only what is specific to Grafana.

A dashboard answers one reader's question. Color on it says good or bad only where a cited source sets the boundary. A dashboard is done only after you render it and inspect the screenshots. `$HOME/.claude/skills/grafana-dashboard/references/options.md` gives the place in the JSON and the exact values of each key named below.

## 1. Start from the reader's question

- Write down who opens the dashboard and what they decide from it. Put that sentence in the dashboard `description`.
- Pick one method for a service dashboard and keep it in every row: RED (rate, errors, duration) for a request-driven service, USE (utilization, saturation, errors) for a resource, or the Four Golden Signals.
- Order rows from general to specific: place the at-a-glance summary on top, then one row per topic, and put raw tables and sync or debug panels last.
- Name the dashboard `<Group> / <Name>` (for example `Cluster / Traefik`), matching the names already in the folder.
- Link to a drill-down dashboard with dashboard `links` or panel links instead of copying its panels.

## 2. Lay out the 24-column grid

- Assume a browser 1,600 px wide. One column is then about 65 px, and one height unit is 30 px, with an 8 px gap between units.
- Put at most 4 summary tiles in a row (`w: 6`). Make a tile narrower (`w: 4` or less) only when its title is one short word.
- Keep every title under about 30 characters at `w: 6`. When a qualifier applies to a whole group, say it once in the row title (such as a row named `Averages`), not in every panel title.
- Make gauges and stat tiles `h: 6` to `h: 8`. A tile shorter than `h: 4` hides its sparkline.
- Make charts `w: 12` (two per row) or `w: 8` (three per row), and `h: 8` or taller. Give the single most important time series the full width.
- Start each topic with a `row` panel. Keep a row expanded unless people rarely read it.

## 3. Choose the panel by the reader's job

- For one value that has a good and a bad range, use a `gauge` with `min`, `max`, and thresholds so the colored band shows where the value sits.
- For one value with no good or bad range, use a `stat` with a sparkline (`graphMode: area`) and `colorMode: none`.
- For several values, each against its own limit, use a `bargauge` with one bar per value.
- For change over time, use a `timeseries`, with lines for rates and averages and bars (`drawStyle: bars`) for per-day counts and sums. When per-day bars have thresholds, use a `barchart` panel instead because it colors each bar whole, while `timeseries` bars are striped.
- For a ratio and its absolute count, such as error rate and error count, place two charts side by side.
- For exact records, such as events or the latest sync per type, place a `table` last on the dashboard.
- Never use a stat tile that only prints a number. Give it a sparkline, a gauge band, or a threshold color.
- When a series is sparse (a few points per month), set `timeFrom` on its panel so the sparkline covers enough points. Grafana then shows that window in the panel header.

## 4. Use color only to say good or bad

- Use three status colors: `green` for good, `#EAB839` for borderline, and `red` for bad. Readers cannot tell yellow from orange unaided, so fold a guideline's finer levels into these three.
- Draw every value that carries no judgment in one gray, `#8e8e8e`, on every such panel, so that no color means no judgment. Do not give each panel its own hue for variety.
- Use categorical colors only when the series are distinct entities. For ordered categories, such as stages or tiers, use one hue from dark to light.
- On a single-series panel without thresholds, set `color.mode: fixed` with the gray instead of `palette-classic`.
- Never let a status color carry the state alone. The value, the unit, and the band position must show it too, so color-blind readers get it.

## 5. Take every threshold from a cited source

- Take each boundary between good and bad from a source you can cite: an SLO, a vendor limit, a standard, or a published guideline. Name the source in the panel `description` (`NEWS2`, `WHO`) and write nothing else there, because the panel editor already shows the query that computes the value.
- If no source exists, use the gray and no description. Do not invent bands.
- Define a metric's threshold steps once and reuse them on its summary tile and its chart.
- Write the steps from the lowest value up. The first step has `value: null` and covers everything below the next step. Every other step applies from its `value` upward. A higher-is-better metric therefore runs red, yellow, green, and a metric with a healthy middle runs red, yellow, green, yellow, red. To flag only the bad zone, make the first step `transparent`.
- Show thresholds on every panel that has them. Show markers on a gauge. On a line, show the color of the state it is in plus a dashed line at each boundary. `options.md` gives the JSON.
- Shade whole bands (`dashed+area`) only when the marks' color already means something else, such as stacked categories. Otherwise even a healthy chart shows a large red band.

## 6. Axes, units, and ranges

- Start the axis at 0 (`min: 0`) whenever 0 is a real value of the quantity: counts, durations, rates, sizes, weight, heart rate, percentages. Do this even when the data sits far from 0, because a cut baseline makes small changes look large. Use a range away from 0 only for a scale whose 0 is arbitrary (°C, a comfort index), and set it to where the guideline bands lie.
- Set both `min` and `max` when both are known: 0–100 for `percent`, 0–1 for `percentunit`, 0–100 for a score.
- To guarantee a range that the data may still exceed, use `axisSoftMin` and `axisSoftMax`. To clip the data, use `min` and `max`.
- When outliers flatten the normal range, measure them first, then pick one fix:
  - Use a hard `max`, which clips, when the outliers are a known one-off such as a backfill. The tooltip still shows the real value.
  - Use a log scale when both the normal and the extreme values matter.
  - Use a percentile in the query (p95 instead of max) when single spikes are noise.
- Always set `unit`, and set `decimals` to the measurement's precision. Use a built-in unit when one exists, or use `suffix:<unit>` when none fits.
- Pick the unit that gives round ticks: minutes with `max: 60` read better than seconds with `max: 3600`.
- Never give one panel two y-axes. Split it into two panels.

## 7. Time series details

- Set `graphTooltip: 1` on the dashboard, so the crosshair moves on every panel at once.
- Keep `lineWidth` at 1–2. Set `fillOpacity` to 0–10 for lines and about 60–80 for bars, and `showPoints: auto`.
- Stack series only when their total is the point. When you do stack, hide each series that is not part of the total from the drawing with a field override (`custom.hideFrom.viz`) and keep it in the tooltip.
- With one series, hide the legend. With many, show it as a table on the right (`legend.displayMode: table`, `placement: right`) with `calcs: [lastNotNull]`, sorted descending.
- When the data source buckets days in UTC, bucket calendar days in the user's time zone inside the query.

## 8. Verify by looking

Do not call a dashboard done from the JSON alone.

1. Run the same Grafana version as production in a container. Provision the dashboard from your working file and give it read-only access to the real data source.
2. Run every panel query through `/api/ds/query` for each default time range, and check that each returns rows without errors.
3. Screenshot the dashboard 1,600 px wide in kiosk mode (`&kiosk`) for each time range people use, such as 30 days and 1 year. Take the whole page with a tall viewport, and a 1600×900 shot of the first screen.
4. Look at each screenshot. Check for cut titles, unreadable tick labels, a sparkline covering its value, empty panels, outliers that flatten a chart, colors without a meaning, text that explains what structure or color can show, and truncated table columns.
5. Fix, render again, and repeat until every check holds. Then run the repo's CI checks on the file.
6. Delete the container, any port-forward, the browser session, and any decrypted credential files.
