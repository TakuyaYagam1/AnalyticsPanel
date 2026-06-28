export function renderLoadingState(root) {
  root.innerHTML = `
    <section class="dashboard-card dashboard-card--skeleton" aria-busy="true" aria-label="Загрузка аналитики">
      <div class="dashboard-header">
        <span class="skeleton-line skeleton-line--title"></span>
        <div class="brand-badge">B</div>
      </div>
      <span class="skeleton-line skeleton-line--select"></span>
      <div class="metrics-grid">
        <span class="metric-card metric-card--skeleton"></span>
        <span class="metric-card metric-card--skeleton"></span>
      </div>
      <div class="chart-section chart-section--skeleton">
        <div class="chart-skeleton" aria-hidden="true">
          <span style="--bar-height: 72px"></span>
          <span style="--bar-height: 96px"></span>
          <span style="--bar-height: 84px"></span>
          <span style="--bar-height: 116px"></span>
          <span style="--bar-height: 140px"></span>
          <span style="--bar-height: 104px"></span>
          <span style="--bar-height: 88px"></span>
        </div>
      </div>
    </section>
  `;
}
