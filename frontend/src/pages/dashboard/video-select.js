export function renderVideoSelect(container, { videos, selectedVideoId, onVideoChange }) {
  container.replaceChildren();

  const label = document.createElement("label");
  label.className = "video-select-label";
  label.htmlFor = "video-select";
  label.textContent = "Видео";

  const selectWrap = document.createElement("div");
  selectWrap.className = "video-select-wrap";

  const select = document.createElement("select");
  select.id = "video-select";
  select.className = "video-select";
  select.dataset.videoSelect = "";

  for (const video of videos) {
    const option = new Option(video.title, String(video.id), false, video.id === selectedVideoId);
    select.add(option);
  }

  select.addEventListener("change", () => {
    onVideoChange(Number(select.value));
  });

  selectWrap.append(select);
  container.append(label, selectWrap);
}
