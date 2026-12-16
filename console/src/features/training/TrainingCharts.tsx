import * as echarts from "echarts/core";
import { LineChart } from "echarts/charts";
import { GridComponent, LegendComponent, TooltipComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
import { useEffect, useRef } from "react";

import { useI18n } from "@/i18n";

echarts.use([LineChart, GridComponent, LegendComponent, TooltipComponent, CanvasRenderer]);

export interface TrainingPoint { step: number; loss?: number; learningRate?: number; tokensPerSecond?: number }

export function TrainingCharts({ points }: { points: TrainingPoint[] }) {
  const { t } = useI18n();
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!ref.current) return;
    const chart = echarts.init(ref.current);
    const bounded = points.slice(-2000);
    chart.setOption({
      tooltip: { trigger: "axis" }, legend: { data: ["loss", "learning rate", "tokens/s"] },
      xAxis: { type: "category", data: bounded.map((p) => p.step) }, yAxis: [{ type: "value" }, { type: "value" }],
      series: [
        { name: "loss", type: "line", showSymbol: false, data: bounded.map((p) => p.loss ?? null), color: "var(--chart-1)" },
        { name: "learning rate", type: "line", showSymbol: false, data: bounded.map((p) => p.learningRate ?? null), color: "var(--chart-2)" },
        { name: "tokens/s", type: "line", yAxisIndex: 1, showSymbol: false, data: bounded.map((p) => p.tokensPerSecond ?? null), color: "var(--chart-3)" },
      ],
    });
    const resize = () => chart.resize(); window.addEventListener("resize", resize);
    return () => { window.removeEventListener("resize", resize); chart.dispose(); };
  }, [points]);
  return <div ref={ref} className="chart" role="img" aria-label={t("training.chart.aria")} />;
}
