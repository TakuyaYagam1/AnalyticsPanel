export function renderErrorState(root, { title, message, onRetry }) {
  root.innerHTML = "";

  const card = document.createElement("section");
  card.className = "dashboard-card dashboard-card--error";
  card.setAttribute("role", "alert");

  const header = document.createElement("header");
  header.className = "dashboard-header";

  const heading = document.createElement("h1");
  heading.textContent = "Аналитика моих видео";

  header.append(heading, createBrandBadge());

  const content = document.createElement("div");
  content.className = "error-state";

  const errorTitle = document.createElement("h2");
  errorTitle.textContent = title;

  const errorMessage = document.createElement("p");
  errorMessage.textContent = message;

  const retryButton = document.createElement("button");
  retryButton.type = "button";
  retryButton.className = "retry-button";
  retryButton.textContent = "Повторить";
  retryButton.addEventListener("click", onRetry);

  content.append(errorTitle, errorMessage, retryButton);
  card.append(header, content);
  root.append(card);
}

function createBrandBadge() {
  const badge = document.createElement("div");
  badge.className = "brand-badge";
  badge.textContent = "B";
  badge.setAttribute("aria-label", "IfBest");
  return badge;
}
