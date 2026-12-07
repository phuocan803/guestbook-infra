const list = document.getElementById("entries");
const statusEl = document.getElementById("status");
const input = document.getElementById("msg");

const fmtTime = (s) => (s ? new Date(s).toLocaleTimeString("vi-VN") : "");

async function fetchLikes() {
  try {
    const res = await fetch("/api/likes");
    if (!res.ok) throw new Error(res.status);
    return (await res.json()).likes;
  } catch {
    return null;
  }
}

async function load() {
  let entries;
  try {
    const res = await fetch("/api/entries");
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || res.status);
    entries = (await res.json()).entries;
  } catch (e) {
    statusEl.textContent = "entry-service: " + e.message;
    return;
  }
  const likes = await fetchLikes();
  list.replaceChildren(...entries.slice().reverse().map((e) => {
    const li = document.createElement("li");
    const time = document.createElement("time");
    time.textContent = fmtTime(e.created_at);
    const text = document.createElement("span");
    text.className = "text";
    text.textContent = e.message;
    const btn = document.createElement("button");
    btn.className = "like";
    btn.disabled = likes === null;
    btn.title = likes === null ? "like-service unavailable" : "Like";
    btn.textContent = "♥ " + (likes?.[e.id] ?? 0);
    btn.onclick = () => like(e.id, btn);
    li.append(time, text, btn);
    return li;
  }));
}

async function like(id, btn) {
  const res = await fetch("/api/likes/" + encodeURIComponent(id), { method: "POST" });
  if (res.ok) {
    btn.textContent = "♥ " + (await res.json()).likes;
  } else {
    statusEl.textContent = "like-service: " + ((await res.json().catch(() => ({}))).error || res.status);
  }
}

document.getElementById("form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  statusEl.textContent = "";
  const res = await fetch("/api/entries", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ message: input.value }),
  });
  if (!res.ok) {
    statusEl.textContent = (await res.json().catch(() => ({}))).error || "Send failed";
    return;
  }
  input.value = "";
  load();
});

load();
setInterval(load, 5000);
