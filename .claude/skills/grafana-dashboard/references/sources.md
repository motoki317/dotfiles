# Sources

## Grafana

- Dashboard best practices (USE, RED, Golden Signals, maturity model, "tell a story", meaningful color, normalized axes, document panels, avoid sprawl): https://grafana.com/docs/grafana/v12.4/visualizations/dashboards/build-dashboards/best-practices/
- Thresholds (base step, absolute and percentage modes, threshold styles): https://grafana.com/docs/grafana/v12.4/panels-visualizations/configure-thresholds/
- Standard options (min, max, unit, decimals, color scheme, no value): https://grafana.com/docs/grafana/v12.4/panels-visualizations/configure-standard-options/
- Value mappings: https://grafana.com/docs/grafana/v12.4/panels-visualizations/configure-value-mappings/
- Overrides: https://grafana.com/docs/grafana/v12.4/panels-visualizations/configure-overrides/
- Panel options (description as Markdown tooltip, repeats): https://grafana.com/docs/grafana/v12.4/visualizations/panels-visualizations/configure-panel-options/
- Stat: https://grafana.com/docs/grafana/v12.4/visualizations/panels-visualizations/visualizations/stat/
- Gauge: https://grafana.com/docs/grafana/v12.4/visualizations/panels-visualizations/visualizations/gauge/
- Bar gauge: https://grafana.com/docs/grafana/v12.4/visualizations/panels-visualizations/visualizations/bar-gauge/
- Time series (soft vs hard min/max, log and symlog scales): https://grafana.com/docs/grafana/v12.4/visualizations/panels-visualizations/visualizations/time-series/
- Dashboard JSON model (gridPos, 24 columns, 30 px per height unit, graphTooltip): https://grafana.com/docs/grafana/v12.4/visualizations/dashboards/build-dashboards/view-dashboard-json-model/
- Image rendering: https://grafana.com/docs/grafana/v12.4/setup-grafana/image-rendering/ and https://grafana.com/docs/grafana/v12.4/visualizations/dashboards/share-dashboards-panels/
- Option ids not in the docs come from the source at tag v12.4.0: `packages/grafana-data/src/types/fieldColor.ts`, `packages/grafana-schema/src/common/common.gen.ts`, `public/app/plugins/panel/{stat,gauge,bargauge}/panelcfg.cue`, `public/app/core/constants.ts` (https://github.com/grafana/grafana/tree/v12.4.0).

## Monitoring methods

- Four Golden Signals, Google SRE book: https://sre.google/sre-book/monitoring-distributed-systems/
- USE method, Brendan Gregg: https://www.brendangregg.com/usemethod.html
- RED method, Tom Wilkie: https://grafana.com/blog/2018/08/02/the-red-method-how-to-instrument-your-services/

## Dashboard and color design

- Stephen Few, "Common Pitfalls in Dashboard Design" (single screen, context for every number, gauges waste space, no decoration, color only to highlight): https://www.perceptualedge.com/articles/Whitepapers/Common_Pitfalls.pdf
- Stephen Few, "Bullet Graph Design Specification" (qualitative ranges, scale from zero): https://www.perceptualedge.com/articles/misc/Bullet_Graph_Design_Spec.pdf
- Stephen Few, "Practical Rules for Using Color in Charts": https://www.perceptualedge.com/articles/visual_business_intelligence/rules_for_using_color.pdf
- Edward Tufte, sparklines: https://www.edwardtufte.com/notebook/sparkline-theory-and-practice-edward-tufte/
- WCAG 2.2 Understanding 1.4.1 Use of Color: https://www.w3.org/WAI/WCAG22/Understanding/use-of-color.html
