// Keeps "Updated 3 h ago" true while the page stays open. The words are those
// of ago in format.go.
const ago = (minutes) => {
  if (minutes < 1) return "just now";
  if (minutes < 60) return `${minutes} min ago`;
  if (minutes < 48 * 60) return `${Math.floor(minutes / 60)} h ago`;
  return `${Math.floor(minutes / (24 * 60))} days ago`;
};

const update = () => {
  for (const time of document.querySelectorAll("time[data-ago]")) {
    time.textContent = ago(Math.floor((Date.now() - Date.parse(time.dateTime)) / 60000));
  }
};

update();
setInterval(update, 60000);
document.addEventListener("visibilitychange", update);
