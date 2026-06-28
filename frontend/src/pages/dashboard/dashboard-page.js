import { getVideoStatistics, listVideos } from "../../api/analytics.js";
import { createViewsChart } from "../chart/views-chart.js";
import { renderErrorState } from "./error-state.js";
import { renderLoadingState } from "./loading-state.js";
import { renderMetricCards } from "./metric-cards.js";
import { renderVideoSelect } from "./video-select.js";

export function mountDashboard(root) {
  let requestVersion = 0;
  let selectedVideoId = null;
  let chart = null;

  async function loadInitialState() {
    requestVersion += 1;
    const version = requestVersion;
    renderLoadingState(root);

    try {
      const videos = await listVideos();
      if (version !== requestVersion) {
        return;
      }

      if (videos.length === 0) {
        renderErrorState(root, {
          title: "Видео не найдены",
          message: "Для автора пока нет тестовых видео.",
          onRetry: loadInitialState
        });
        return;
      }

      selectedVideoId = videos[0].id;
      renderDashboard(root, videos, selectedVideoId, handleVideoChange);
      chart = createViewsChart(root.querySelector("[data-chart-canvas]"));
      await loadStatistics(selectedVideoId);
    } catch (error) {
      if (version === requestVersion) {
        renderErrorState(root, {
          title: "Не удалось загрузить аналитику",
          message: error.message,
          onRetry: loadInitialState
        });
      }
    }
  }

  async function handleVideoChange(videoId) {
    if (videoId === selectedVideoId) {
      return;
    }

    selectedVideoId = videoId;
    await loadStatistics(videoId);
  }

  async function loadStatistics(videoId) {
    requestVersion += 1;
    const version = requestVersion;
    const elements = getDashboardElements(root);

    setStatisticsLoading(elements, true);

    try {
      const statistics = await getVideoStatistics(videoId);
      if (version !== requestVersion) {
        return;
      }

      renderMetricCards(elements.metrics, statistics);
      setStatisticsLoading(elements, false);
      chart.render(statistics.views_by_day);
    } catch (error) {
      if (version === requestVersion) {
        chart?.destroy();
        renderErrorState(root, {
          title: "Не удалось обновить статистику",
          message: error.message,
          onRetry: loadInitialState
        });
      }
    }
  }

  loadInitialState();
}

function renderDashboard(root, videos, selectedVideoId, onVideoChange) {
  root.innerHTML = "";

  const card = document.createElement("section");
  card.className = "dashboard-card";
  card.setAttribute("aria-labelledby", "dashboard-title");

  const header = document.createElement("header");
  header.className = "dashboard-header";

  const title = document.createElement("h1");
  title.id = "dashboard-title";
  title.textContent = "Аналитика моих видео";

  header.append(title, createBrandBadge());

  const controls = document.createElement("div");
  controls.className = "dashboard-controls";
  renderVideoSelect(controls, { videos, selectedVideoId, onVideoChange });

  const metrics = document.createElement("div");
  metrics.className = "metrics-grid";
  metrics.dataset.metrics = "";
  renderMetricCards(metrics, null);

  const chartSection = document.createElement("section");
  chartSection.className = "chart-section";
  chartSection.setAttribute("aria-labelledby", "views-chart-title");

  const chartTitle = document.createElement("h2");
  chartTitle.id = "views-chart-title";
  chartTitle.textContent = "Просмотры за последние 7 дней";

  const chartFrame = document.createElement("div");
  chartFrame.className = "chart-frame";

  const skeleton = document.createElement("div");
  skeleton.className = "chart-skeleton";
  skeleton.dataset.chartSkeleton = "";
  skeleton.setAttribute("aria-hidden", "true");
  skeleton.append(...[72, 94, 84, 116, 140, 104, 88].map(createSkeletonBar));

  const canvas = document.createElement("canvas");
  canvas.dataset.chartCanvas = "";
  canvas.setAttribute("aria-label", "График просмотров по дням");
  canvas.setAttribute("role", "img");
  canvas.hidden = true;

  chartFrame.append(skeleton, canvas);
  chartSection.append(chartTitle, chartFrame);
  card.append(header, controls, metrics, chartSection);
  root.append(card);
}

function createBrandBadge() {
  const badge = document.createElement("div");
  badge.className = "brand-badge";
  badge.textContent = "B";
  badge.setAttribute("aria-label", "IfBest");
  return badge;
}

function createSkeletonBar(height) {
  const bar = document.createElement("span");
  bar.style.setProperty("--bar-height", `${height}px`);
  return bar;
}

function getDashboardElements(root) {
  return {
    card: root.querySelector(".dashboard-card"),
    select: root.querySelector("[data-video-select]"),
    metrics: root.querySelector("[data-metrics]"),
    chartSkeleton: root.querySelector("[data-chart-skeleton]"),
    chartCanvas: root.querySelector("[data-chart-canvas]")
  };
}

function setStatisticsLoading(elements, isLoading) {
  elements.card.setAttribute("aria-busy", String(isLoading));
  elements.card.classList.toggle("dashboard-card--loading", isLoading);
  elements.select.disabled = isLoading;
  elements.chartSkeleton.hidden = !isLoading;
  elements.chartCanvas.hidden = isLoading;

  if (isLoading) {
    renderMetricCards(elements.metrics, null);
  }
}
