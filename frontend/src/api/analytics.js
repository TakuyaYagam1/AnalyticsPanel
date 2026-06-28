const API_PREFIX = "/api/v1";

export async function listVideos() {
  const videos = await requestJSON(`${API_PREFIX}/videos`);

  if (!Array.isArray(videos)) {
    throw new Error("API returned an invalid videos response");
  }

  return videos;
}

export async function getVideoStatistics(videoId) {
  return requestJSON(`${API_PREFIX}/videos/${encodeURIComponent(videoId)}/statistics`);
}

async function requestJSON(url) {
  const response = await fetch(url, {
    headers: {
      Accept: "application/json"
    }
  });

  if (!response.ok) {
    const payload = await readErrorPayload(response);
    throw new Error(payload?.error ?? `API request failed with status ${response.status}`);
  }

  return response.json();
}

async function readErrorPayload(response) {
  const contentType = response.headers.get("content-type") ?? "";

  if (!contentType.includes("application/json")) {
    return null;
  }

  try {
    return await response.json();
  } catch {
    return null;
  }
}
