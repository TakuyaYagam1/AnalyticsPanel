import { listVideos } from "./api/analytics.js";

async function boot() {
  const videos = await listVideos();
  console.info("analytics api is reachable", { videosCount: videos.length });
}

boot().catch((error) => {
  console.error("analytics api check failed", error);
});
