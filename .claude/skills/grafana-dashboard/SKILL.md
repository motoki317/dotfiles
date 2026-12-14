---
name: grafana-dashboard
description: Design rules and a render-and-look check for Grafana dashboards. Use when you create or edit a Grafana dashboard or panel, including dashboard JSON (classic `panels` or v2 `elements`), provisioned dashboard files, or a request to make a dashboard easier to read.
---

# Grafana dashboard

Load `/dataviz` first. It owns chart form, palettes, and mark specs. This skill adds the Grafana-specific rules on top. Option names below are JSON keys under `fieldConfig.defaults` or `options`; `references/options.md` lists the exact values.

## 1. Start from the question

- Write down who opens the dashboard and what they decide from it. Put that sentence in the dashboard `description`.
- Pick one method for service dashboards and keep it across rows: RED (rate, errors, duration) for request-driven services, USE (utilization, saturation, errors) for resources, or the Four Golden Signals.
- Order rows from general to specific. Put the at-a-glance summary on top, then one row per topic, then raw tables and sync or debug panels last.
- Name the dashboard `<Group> / <Name>` (for example `Cluster / Traefik`). Match the names already in the folder.
- Link drill-down dashboards with dashboard `links` or panel links instead of copying their panels.

## 2. Layout on the 24-column grid

- Assume a 1,600 px wide browser: one column is about 65 px, one height unit is 30 px plus an 8 px gap.
- Put at most 4 summary tiles in a row (`w: 6`). Use `w: 4` or narrower only for a tile whose title is one short word.
- Keep every title under about 30 characters at `w: 6`. Say a qualifier shared by a group once, in its row title (a row named `Averages`), not in every panel title.
- Give gauges and stat tiles `h: 6` to `h: 8`. A tile under `h: 4` hides its sparkline.
- Size charts `w: 12` (two per row) or `w: 8` (three per row), `h: 8` or more. Give the single most important time series the full width.
- Start each topic with a `row` panel. Keep rows expanded unless the row is rarely read.

## 3. Choose the panel by the reader's job

- One value that has a good or bad range: `gauge` with `min`, `max`, and thresholds. The colored band shows where the value sits.
- One value with no judgment: `stat` with `graphMode: area` (sparkline) and `colorMode: none`.
- Several values against their own limits: `bargauge`, one bar per row.
- Change over time: `timeseries`. Use `drawStyle: bars` for per-day counts and sums, and lines for rates and averages.
- A ratio and its absolute count (error rate and error count): two charts side by side, never two axes.
- Exact records (events, latest sync per type): `table`, last on the dashboard.
- Do not use a stat tile that only prints a number. Give it a sparkline, a gauge band, or a threshold color.
- For a sparse series (a few points per month), set `timeFrom` on that panel so the sparkline covers enough points. Grafana then shows the window on the panel header.

## 4. Color explains itself

- Pick colors a reader understands without a legend. Never add a color legend panel or a color key in descriptions.
- Use three status steps: `green` good, `#EAB839` borderline, `red` bad. Readers cannot tell yellow from orange unaided, so fold a guideline's finer levels into these three.
- Draw values with no judgment in one gray (`#8e8e8e`), on every such panel, so no color means no judgment. Do not give each panel its own hue for variety.
- Use categorical colors only when series are distinct entities. For ordered categories (stages, tiers), use one hue from dark to light.
- Do not set `color.mode: palette-classic` on a single-series panel. Set `fixed` with the neutral color.
- Status color never stands alone. The value, the unit, and the band position also carry the state, which covers color-blind readers.

## 5. Thresholds show good and bad

- Take every good or bad boundary from a cited source: an SLO, a vendor limit, a standard, or a published guideline. Name the source in the panel `description` (`NEWS2`, `WHO`), nothing more.
- If no source exists, use the neutral gray and no description. Do not invent bands.
- Define each metric's threshold steps once and reuse them on its summary tile and its chart.
- On gauges, set `color.mode: thresholds` and `showThresholdMarkers: true`.
- On time series, color the data by its state and mark the boundaries with `custom.thresholdsStyle.mode: dashed`: lines take `color.mode: thresholds` with `custom.gradientMode: scheme`. For per-day bars use a `barchart` panel with `color.mode: thresholds`, which colors each bar whole (time series bars stripe instead).
- Use `dashed+area` bands only when the marks' color already means something else, such as stacked categories. Full-height bands wash a healthy chart in red.
- To flag only the bad zone, make the base step `transparent`, then add warning and critical steps.
- For "higher is better" metrics, order the steps red, yellow, green. For a healthy band in the middle, go red, yellow, green, yellow, red.
- The base step has `value: null` and means minus infinity. Steps apply at `>= value`.

## 6. Axes, units, and ranges

- Set `min: 0` whenever the quantity can reach 0: counts, durations, sums, rates, delays, sizes.
- Set both `min` and `max` when both are known: 0–100 for `percent`, 0–1 for `percentunit`, 0–100 for a score.
- Start the axis at 0 whenever 0 is a meaningful physical value (weight, body fat, heart rate, a percentage), even when the data sits far from 0: a cut baseline makes small changes look large. Use a non-zero range only for interval scales whose 0 is arbitrary (°C, a comfort index), and set it to where the guideline bands live.
- Use `axisSoftMin` / `axisSoftMax` to guarantee a range that data may exceed. Use hard `min` / `max` to clip.
- For outliers that flatten the normal range, measure them first. Then pick one:
  - Hard `max` (clips): when the outliers are a known one-off, like a backfill. The tooltip still shows the real value.
  - Log scale (`custom.scaleDistribution: {type: log, log: 10}`): when both the normal and the extreme values matter.
  - Percentile in the query (p95 instead of max): when single spikes are noise.
- Always set `unit`, with `decimals` to match the measurement's precision. Use a built-in unit when one exists (`bpm`, `masskg`, `lengthkm`, `kcal`, `s`, `m`, `h`, `locale` for thousands separators). Otherwise use `suffix: <unit>`.
- Pick the unit that gives round ticks. Minutes with `max: 60` read better than seconds with `max: 3600`.
- Never use two y-axes in one panel. Split the panel instead.

## 7. Text is the last resort

- Explain through grouping, position, and the color encoding first. Add a label, legend, or description only for what they cannot show: a legend naming stacked categories, a threshold source name.
- Leave how a value is computed in the query, where the panel editor shows it.

## 8. Time series details

- Set `graphTooltip: 1` (shared crosshair) on the dashboard.
- Keep `lineWidth` at 1–2, `fillOpacity` 0–10 for lines and about 60–80 for bars. Set `showPoints: auto`.
- Do not stack unless the stack total is the point. When you do stack, hide series that are not part of the total from the drawing with `custom.hideFrom.viz` and keep them in the tooltip.
- For one series, hide the legend. For many series, use `legend.displayMode: table`, `placement: right`, with `calcs: [lastNotNull]`, sorted descending.
- Bucket calendar days in the user's time zone inside the query when the data source buckets in UTC.

## 9. Verify by looking

Do not call a dashboard done from the JSON alone.

1. Run the same Grafana version as production in a container, with the dashboard provisioned from the working file and read-only access to the real data source.
2. Run every panel query through `/api/ds/query` for each default time range, and check that every query returns rows without errors.
3. Screenshot the dashboard at 1,600 px wide in kiosk mode (`&kiosk`) for each time range people use (for example 30 days and 1 year). Take the whole page with a tall viewport, plus a 1600×900 shot of the first screen.
4. Look at each screenshot. Check for cut titles, unreadable tick labels, a sparkline covering its value, empty panels, outliers that flatten a chart, colors without a meaning, text that explains what structure or color could show, and truncated table columns.
5. Fix, regenerate, and repeat until every check holds. Then run the repo's CI checks on the file.
6. Delete the container, any port-forward, the browser session, and any decrypted credential files.

See `references/sources.md` for the documents behind these rules.
