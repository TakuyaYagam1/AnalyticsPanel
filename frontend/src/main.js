import { mountDashboard } from "./pages/dashboard/dashboard-page.js";

const root = document.querySelector("#app");

if (!root) {
  throw new Error("Dashboard root element was not found");
}

mountDashboard(root);
