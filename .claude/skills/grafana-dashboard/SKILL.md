---
name: grafana-dashboard
description: Design rules and a render-and-look check for Grafana dashboards. Use when you create or edit a Grafana dashboard or panel, including dashboard JSON (classic `panels` or v2 `elements`), provisioned dashboard files, or a request to make a dashboard easier to read.
---

# Grafana dashboard

A dashboard answers one reader's question. Color says good or bad only where a cited source sets the boundary. Set each scale yourself. The dashboard is done only after you render it and look at the screenshots.

Load `/dataviz` first for chart form and palettes. `$HOME/.claude/skills/grafana-dashboard/references/options.md` gives the JSON place and values of each key below.

## 1. Build for one reader's question

- Put who opens the dashboard and what they decide from it in the dashboard `description`.
- For a service, use one method in every row: RED for a request-driven service, USE for a resource, or the Four Golden Signals.
- Put the summary on top, then one expanded `row` per topic, and raw tables and debug panels last.
- Name the dashboard `<Group> / <Name>` (such as `Cluster / Traefik`), like the others in its folder.
- Link to a drill-down dashboard instead of copying its panels.

## 2. Make it readable at 1,600 px

- Put at most 4 summary tiles in a row (`w: 6`), `h: 6` to `h: 8`. Make a tile narrower only when its title is one short word.
- Keep titles under about 30 characters. Put a qualifier for a whole group in the row title (such as `Averages`), not in each panel title.
- Make charts `w: 12` or `w: 8` and `h: 8` or taller. Give the most important time series the full width.

## 3. Give each value a band or a trend

- One value with a good and a bad range: a `gauge` with `min`, `max`, and thresholds.
- One value without such a range: a `stat` with a sparkline (`graphMode: area`) and `colorMode: none`. Never show a number alone.
- Several values, each against its own limit: a `bargauge`.
- Change over time: a `timeseries`, with lines for rates and averages and bars for per-day counts. Use a `barchart` panel for per-day bars with thresholds, because it gives each bar one color.
- A ratio and its count (error rate and error count): two charts side by side.
- Exact records: a `table` at the end.
- A series with a few points a month: set `timeFrom` on its panel so that the sparkline has enough points.
- Use one y-axis per panel.

## 4. Use color only to say good or bad, from a cited source

- Use `green`, `#EAB839`, and `red`. Fold a guideline's finer levels into these three, because readers cannot tell yellow from orange.
- Take each boundary from a source you can cite: an SLO, a vendor limit, a standard, or a guideline. Put only its name in the panel `description` (`NEWS2`, `WHO`).
- Without a source, use no thresholds and show the value in gray `#8e8e8e` with `color.mode: fixed`, not `palette-classic`. Use this gray on every panel without a judgment.
- Use categorical colors only for distinct entities, and one hue from dark to light for ordered categories.
- Show a status by its value and band too, not by color alone.
- Define a metric's threshold steps once, and use them on its tile and its chart. To mark only the bad range, make the first step `transparent`.
- Show thresholds on each panel that has them: markers on a gauge, and on a line, the state color plus a dashed line at each boundary. Shade whole bands (`dashed+area`) only when the series color already means something else, or a healthy chart shows a large red band.

## 5. Set each scale and unit yourself

- Start the axis at 0 when 0 is a real value (a count, a duration, a percentage), even when the data is far from 0. Start elsewhere only for a scale whose 0 is arbitrary (°C, a comfort index), and then show the guideline bands.
- Set both `min` and `max` when both are known, such as 0–100 for `percent`.
- When outliers flatten the normal range, measure them, then use a hard `max` for a known one-time event, a log scale when both ranges matter, or a percentile in the query when spikes are noise.
- Always set `unit`, and set `decimals` to the measurement's precision. Pick the unit that gives round ticks (minutes with `max: 60`, not seconds with `max: 3600`).

## 6. Change the time series defaults that mislead

- Set `graphTooltip: 1` on the dashboard, and `fillOpacity` to about 60–80 for bars.
- Stack series only when their total is the point. Hide each series outside the total from the chart with `custom.hideFrom.viz`, and keep it in the tooltip.
- Hide the legend for one series. For many, show it as a table on the right with `calcs: [lastNotNull]`, in descending order.
- When the data source groups days in UTC, group calendar days in the user's time zone in the query.

## 7. Verify by looking

1. Run the production Grafana version in a container, provisioned from your working file, with read-only access to the real data source.
2. Run each panel query through `/api/ds/query` for each default time range, and check that it returns rows without errors.
3. Take screenshots 1,600 px wide in kiosk mode for each time range people use: the whole page, and a 1600×900 shot of the first screen.
4. Look for cut titles, unreadable ticks, a sparkline over its value, empty panels, flattened charts, colors without a meaning, text that structure could replace, and cut table columns. Fix and render again until none is left, then run the repo's CI checks.
5. Delete the container, any port-forward, the browser session, and any decrypted credential files.
