export const CHART_DAYS = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];

export function createViewsChartConfig(viewsByDay) {
  return {
    type: "bar",
    data: {
      labels: CHART_DAYS,
      datasets: [
        {
          label: "Просмотры",
          data: normalizeViews(viewsByDay),
          backgroundColor: ["#ad2d31", "#ad2d31", "#ad2d31", "#ad2d31", "#ad2d31", "#dc5a2f", "#dc5a2f"],
          borderRadius: 6,
          borderSkipped: false,
          maxBarThickness: 86
        }
      ]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: {
        duration: 220
      },
      plugins: {
        legend: {
          display: false
        },
        tooltip: {
          displayColors: false,
          callbacks: {
            label(context) {
              return `${context.parsed.y} просмотров`;
            }
          }
        }
      },
      scales: {
        x: {
          grid: {
            display: false
          },
          border: {
            display: false
          },
          ticks: {
            color: "#57534e",
            font: {
              size: 14
            }
          }
        },
        y: {
          beginAtZero: true,
          border: {
            display: false
          },
          grid: {
            color: "rgba(140, 132, 116, 0.16)"
          },
          ticks: {
            color: "#78716c",
            precision: 0,
            maxTicksLimit: 5,
            font: {
              size: 13
            }
          }
        }
      }
    }
  };
}

export function normalizeViews(viewsByDay) {
  const values = Array.isArray(viewsByDay) ? viewsByDay : [];
  return CHART_DAYS.map((_, index) => Number(values[index] ?? 0));
}
