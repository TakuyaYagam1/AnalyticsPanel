import { createViewsChartConfig, normalizeViews } from "./chart-config.js";

export function createViewsChart(canvas) {
  let chart = null;

  return {
    render(viewsByDay) {
      const Chart = getChartConstructor();
      const data = normalizeViews(viewsByDay);

      if (chart) {
        chart.data.datasets[0].data = data;
        chart.update();
        return;
      }

      chart = new Chart(canvas, createViewsChartConfig(data));
    },
    destroy() {
      if (chart) {
        chart.destroy();
        chart = null;
      }
    }
  };
}

function getChartConstructor() {
  if (!window.Chart) {
    throw new Error("Chart.js не загрузился");
  }

  return window.Chart;
}
