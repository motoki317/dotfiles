# Grafana option values (12.x)

Exact JSON values for the options the skill names, from the [12.4 docs](https://grafana.com/docs/grafana/v12.4/visualizations/) and, where they name no ids, from the source at [`v12.4.0`](https://github.com/grafana/grafana/tree/v12.4.0): `packages/grafana-data/src/types/fieldColor.ts`, `packages/grafana-schema/src/common/common.gen.ts`, and `public/app/plugins/panel/*/panelcfg.cue`.

## Field config (`fieldConfig.defaults`)

- `min`, `max`: hard limits. Gauges and percentage thresholds use them; unset means computed from all fields in the panel.
- `unit`: built-in id such as `bpm`, `masskg`, `lengthkm`, `kcal`, `s`, `m`, `h`, or `locale` (thousands separators), or a custom form `suffix:<text>`, `prefix:<text>`, `si:<unit>`, `count:<unit>`, `currency:<code>`, `time:<format>`.
- `decimals`: empty means automatic.
- `noValue`: text for an empty result (default `-`).
- `color.mode`: `fixed` (with `fixedColor`), `shades`, `thresholds`, `palette-classic`, `palette-classic-by-name`, `palette-saturated`, `continuous-GrYlRd`, `continuous-RdYlGr`, `continuous-BlYlRd`, `continuous-YlRd`, `continuous-BlPu`, `continuous-YlBl`, `continuous-blues`, `continuous-reds`, `continuous-greens`, `continuous-purples`, `continuous-viridis`, `continuous-magma`, `continuous-plasma`, `continuous-inferno`, `continuous-cividis`.
- `thresholds`: `{mode: absolute | percentage, steps: [{value: null, color}, {value, color}, ...]}`. The first step is the base (minus infinity). Percentage steps are written as 0–100.
- `mappings`: types `value`, `range` (`from`/`to`, null = unbounded), `regex`, `special` (`true`, `false`, `null`, `nan`, `null+nan`, `empty`). Mapped text skips unit formatting.

## Showing thresholds (`fieldConfig.defaults`; `showThresholdMarkers` is under `options`)

- Gauge: `color.mode: thresholds` and `showThresholdMarkers: true`.
- Time series line: `color.mode: thresholds` with `custom.gradientMode: scheme` colors the line by state, and `custom.thresholdsStyle.mode: dashed` draws the boundaries.
- Bars: a `barchart` panel with `color.mode: thresholds`.

## Legend (`options.legend`)

`showLegend`, `displayMode: list | table | hidden`, `placement: bottom | right`, `calcs` (same ids as `reduceOptions.calcs`), `sortBy` (the column title, such as `Last *` for `lastNotNull`), `sortDesc`, `width`.

## Overrides (`fieldConfig.overrides[].matcher.id`)

`byName`, `byRegexp`, `byType`, `byFrameRefID`, `byValue`. Override-only properties include `custom.fillBelowTo` and `custom.hideFrom` (`{viz, legend, tooltip}`).

## Time series (`fieldConfig.defaults.custom`)

- `drawStyle`: `line`, `bars`, `points`. `barWidthFactor` sets bar width (0.5 = half the slot).
- `lineWidth`, `fillOpacity` (0–100), `showPoints` (`auto`, `always`, `never`), `pointSize`.
- `gradientMode`: `none`, `opacity`, `hue`, `scheme`. With `scheme` and `color.mode: thresholds`, the line changes color as it crosses thresholds.
- `axisSoftMin`, `axisSoftMax`: the axis shows at least this range; data beyond still widens it.
- Hard `min` / `max` (field level) clip values past them.
- `scaleDistribution`: `{type: linear}`, `{type: log, log: 2 | 10}`, `{type: symlog, log: 10, linearThreshold: <n>}`.
- `axisCenteredZero`: true centers 0.
- `stacking.mode`: `none`, `normal`, `percent`.
- `thresholdsStyle.mode`: `off`, `line`, `dashed`, `area`, `line+area`, `dashed+area`.
- `spanNulls`: boolean or the largest gap in ms to connect. `insertNulls`: boolean or a gap in ms that breaks the line.

## Stat (`options`)

- `colorMode`: `none`, `value`, `background`, `background_solid`. With `none`, the value is plain text and the sparkline still takes the field color, so a gray `fixed` color keeps the value readable over it.
- `graphMode`: `none`, `area`. The sparkline needs a time column and hides itself when the panel is too small.
- `textMode`: `auto`, `value`, `value_and_name`, `name`, `none`. `wideLayout` applies to `value_and_name`.
- `justifyMode`: `auto`, `center`. `orientation`: `auto`, `horizontal`, `vertical`.
- `reduceOptions`: `{calcs: [lastNotNull | mean | max | ...], fields, values, limit}`.
- `showPercentChange` with `percentChangeColorMode`: `standard`, `inverted`, `same_as_value`.
- `text.titleSize`, `text.valueSize`: pixels.

## Gauge (`options`)

`showThresholdMarkers` (default true), `showThresholdLabels` (default false), `sizing: auto | manual`, `minVizWidth`, `minVizHeight`, `orientation`, `reduceOptions`. Unset `min`/`max` come from the whole data set, so a gauge without them moves its scale as data changes.

## Bar gauge (`options`)

`displayMode`: `basic`, `gradient`, `lcd`. `valueMode`: `color`, `text`, `hidden`. `namePlacement`: `auto`, `top`, `left`, `hidden`. `showUnfilled` (default true). `sizing`, `minVizWidth`, `minVizHeight`, `maxVizHeight`, `orientation`.

## Bar chart (`options`)

`xField` (a time column works), `orientation`, `showValue: auto | never | always`, `barWidth`, `groupWidth`, `stacking`, `xTickLabelSpacing`. With `color.mode: thresholds` each bar takes its value's color; `custom.thresholdsStyle` draws the boundaries.

## Dashboard and layout

- `gridPos`: `{x, y, w, h}`. `w` is 1–24 columns. `h` is 30 px per unit with 8 px gaps (`h: 8` is about 296 px).
- `row` panels: `{type: row, title, collapsed, panels: []}`. `panels` holds children only while collapsed.
- Repeats: `repeat: <variable>`, `repeatDirection: h | v`, `maxPerRow`.
- Panel `timeFrom` / `timeShift` override the dashboard range for one panel.
- Dashboard: `description`, `links`, `graphTooltip` (0 off, 1 shared crosshair, 2 shared tooltip), `time`, `refresh` (leave empty unless the data changes faster than people look).

## Rendering

- The image renderer is a separate service. With it, `/render/d-solo/<uid>?panelId=<id>&width=&height=&from=&to=&tz=` renders one panel.
- Without it, open `/d/<uid>?from=&to=&kiosk` in a headless browser with a fixed viewport and take a screenshot. Add `&viewPanel=panel-<id>` for one panel.
