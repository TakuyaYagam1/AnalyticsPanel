const METRIC_DEFINITIONS = [
  {
    label: "Просмотры за все время",
    field: "views_total"
  },
  {
    label: "Лайки за все время",
    field: "likes_total"
  }
];

const numberFormatter = new Intl.NumberFormat("ru-RU");

export function renderMetricCards(container, statistics) {
  container.replaceChildren(...METRIC_DEFINITIONS.map((metric) => createMetricCard(metric, statistics)));
}

function createMetricCard(metric, statistics) {
  const card = document.createElement("article");
  card.className = "metric-card";

  const label = document.createElement("p");
  label.className = "metric-card__label";
  label.textContent = metric.label;

  const value = document.createElement("strong");
  value.className = "metric-card__value";

  if (statistics) {
    value.textContent = numberFormatter.format(statistics[metric.field]);
  } else {
    value.classList.add("metric-card__value--skeleton");
    value.setAttribute("aria-hidden", "true");
  }

  card.append(label, value);
  return card;
}
