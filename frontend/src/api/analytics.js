const API_PREFIX = "/api/v1";

export async function listVideos() {
  return requestJSON(`${API_PREFIX}/videos`);
}

export async function getVideoStatistics(videoId) {
  return requestJSON(`${API_PREFIX}/videos/${videoId}/statistics`);
}

async function requestJSON(url) {
  const response = await fetch(url, {
    headers: {
      Accept: "application/json"
    }
  });

  if (!response.ok) {
    throw new Error(`API request failed with status ${response.status}`);
  }

  return response.json();
}
