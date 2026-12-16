import * as echarts from "echarts/core";
import { LineChart } from "echarts/charts";
import { GridComponent, TooltipComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
import { useEffect, useRef } from "react";
import { useI18n } from "@/i18n";
import { downsampleLttb, type MetricPoint } from "./downsample";

echarts.use([LineChart, GridComponent, TooltipComponent, CanvasRenderer]);

export function MetricChart({ title, points, budget = 800 }: { title: string; points: MetricPoint[]; budget?: number }) {
  const { t } = useI18n();
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!ref.current) return;
    const chart = echarts.init(ref.current); const bounded = downsampleLttb(points, budget);
    chart.setOption({ tooltip: { trigger: "axis" }, xAxis: { type: "time" }, yAxis: { type: "value", scale: true }, series: [{ name: title, type: "line", showSymbol: false, connectNulls: false, data: bounded.map((point) => [point.x, point.y]), color: "var(--chart-1)" }] });
    return () => chart.dispose();
  }, [budget, points, title]);
  return <div className="chart" ref={ref} role="img" aria-label={t("monitoring.chart.aria", { title })} />;
}
