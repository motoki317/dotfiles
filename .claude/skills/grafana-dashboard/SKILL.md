---
name: grafana-dashboard
description: Design rules and a render-and-look check for Grafana dashboards. Use when you create or edit a Grafana dashboard or panel, including dashboard JSON (classic `panels` or v2 `elements`), provisioned dashboard files, or a request to make a dashboard easier to read.
---

# Grafana dashboard

A dashboard answers one reader's question. Color says good or bad only where a cited source sets the boundary. Set each scale yourself instead of leaving it to Grafana. The dashboard is done only after you render it and look at the screenshots.

Load `/dataviz` first. It owns chart form, palettes, and mark specs. `$HOME/.claude/skills/grafana-dashboard/references/options.md` gives the place in the JSON and the exact values of each key named below.

## 1. Build for one reader's question

- Write down who opens the dashboard and what they decide from it. Put that sentence in the dashboard `description`.
- For a service dashboard, pick one method and use it in every row: RED (rate, errors, duration) for a request-driven service, USE (utilization, saturation, errors) for a resource, or the Four Golden Signals.
- Put the summary on top, then one `row` panel per topic, and raw tables and sync or debug panels last. Keep a row expanded unless people rarely read it.
- Name the dashboard `<Group> / <Name>` (for example `Cluster / Traefik`), like the names already in its folder.
- Link to a drill-down dashboard with dashboard `links` or panel links. Do not copy its panels.

## 2. Make it readable at 1,600 px

- Lay out the 24-column grid for a browser 1,600 px wide.
- Put at most 4 summary tiles in a row (`w: 6`). Make a tile narrower (`w: 4` or less) only when its title is one short word.
- Keep each title under about 30 characters at `w: 6`. When a qualifier applies to a whole group, put it once in the row title (such as a row named `Averages`), not in each panel title.
- Make gauges and stat tiles `h: 6` to `h: 8`.
- Make charts `w: 12` (two per row) or `w: 8` (three per row), and `h: 8` or taller. Give the most important time series the full width.

## 3. Give each value a band or a trend

- For one value with a good and a bad range, use a `gauge` with `min`, `max`, and thresholds.
- For one value with no good or bad range, use a `stat` with a sparkline (`graphMode: area`) and `colorMode: none`. Never use a stat tile that shows only a number.
- For several values, each against its own limit, use a `bargauge`.
- For change over time, use a `timeseries`: lines for rates and averages, and bars (`drawStyle: bars`) for per-day counts and sums. When per-day bars have thresholds, use a `barchart` panel, which gives each bar one color.
- For a ratio and its absolute count, such as error rate and error count, put two charts side by side.
- For exact records, such as events, put a `table` at the end of the dashboard.
- When a series has few points (a few per month), set `timeFrom` on its panel so that the sparkline has enough points.
- Give a panel only one y-axis. If you need two, make two panels.

## 4. Use color only to say good or bad, from a cited source

- Use three status colors: `green` for good, `#EAB839` for borderline, and `red` for bad. Readers cannot tell yellow from orange, so fold a guideline's finer levels into these three.
- Take each boundary between good and bad from a source you can cite: an SLO, a vendor limit, a standard, or a published guideline. Put only the source's name in the panel `description` (`NEWS2`, `WHO`), because the panel editor already shows the query.
- When no source exists, use no thresholds and no description. Show the value in gray `#8e8e8e` with `color.mode: fixed`, not `palette-classic`. Use this one gray on every panel without a judgment, so that a color always means a judgment.
- Use categorical colors only for distinct entities. For ordered categories, such as stages or tiers, use one hue from dark to light.
- Show a status by the value, the unit, and the band position too, not by color alone.
- Define the threshold steps of a metric once, and use them on its summary tile and its chart. To mark only the bad range, make the first step `transparent`.
- Show the thresholds on each panel that has them: markers on a gauge, and on a line, the color of its current state plus a dashed line at each boundary. Shade whole bands (`dashed+area`) only when the color of the series already means something else, such as stacked categories. Otherwise a healthy chart shows a large red band.

## 5. Set each scale and unit yourself

- Start the axis at 0 (`min: 0`) when 0 is a real value of the quantity, such as a count, a duration, or a percentage. Do this even when the data is far from 0, because an axis that does not start at 0 makes small changes look large. Start away from 0 only for a scale whose 0 is arbitrary (°C, a comfort index), and then show the range of the guideline bands.
- Set both `min` and `max` when both are known, such as 0–100 for `percent`.
- When outliers flatten the normal range, measure them first. Then pick one fix:
  - A hard `max`, when the outliers are a known one-time event such as a backfill.
  - A log scale, when both the normal and the extreme values matter.
  - A percentile in the query (p95 instead of max), when single spikes are noise.
- Always set `unit`, and set `decimals` to the precision of the measurement.
- Pick the unit that gives round ticks: minutes with `max: 60` read better than seconds with `max: 3600`.

## 6. Change the time series defaults that mislead

- Set `graphTooltip: 1` on the dashboard.
- Set `fillOpacity` to about 60–80 for bars.
- Stack series only when their total is the point. When you stack, hide each series that is not part of the total from the chart with a field override (`custom.hideFrom.viz`), and keep it in the tooltip.
- With one series, hide the legend. With many, show it as a table on the right with `calcs: [lastNotNull]`, in descending order.
- When the data source groups days in UTC, group calendar days in the user's time zone in the query.

## 7. Verify by looking

1. Run the same Grafana version as production in a container. Provision the dashboard from your working file, and give it read-only access to the real data source.
2. Run each panel query through `/api/ds/query` for each default time range. Check that each query returns rows without errors.
3. Take screenshots 1,600 px wide in kiosk mode for each time range that people use, such as 30 days and 1 year. Take the whole page with a tall viewport, and a 1600×900 shot of the first screen.
4. Look at each screenshot. Check for cut titles, unreadable tick labels, a sparkline over its value, empty panels, outliers that flatten a chart, colors without a meaning, text that explains what structure or color can show, and cut table columns.
5. Fix each problem and render again, until every check holds. Then run the repo's CI checks on the file.
6. Delete the container, any port-forward, the browser session, and any decrypted credential files.
