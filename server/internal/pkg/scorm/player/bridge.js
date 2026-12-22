// The parent transfers one private channel before any course code runs.
const config = JSON.parse(document.querySelector("#config").textContent);
function connect(event) {
  if (
    event.origin !== config.origin ||
    event.source !== parent ||
    !event.ports[0]
  )
    return;
  window.removeEventListener("message", connect);
  const port = event.ports[0];
  const send = (type, data) => port.postMessage({ type, data });
  const { snapshot, review, learner } = event.data;
  const modern = config.version === "2004";
  const Runtime = modern ? window.Scorm2004API : window.Scorm12API;
  const api = new Runtime({ lmsCommitUrl: false, logLevel: 4 });
  window[modern ? "API_1484_11" : "API"] = api;
  const cmi = snapshot?.cmi ?? {};
  const entry = snapshot?.cmi ? "resume" : "ab-initio";
  const mode = review ? "review" : "normal";
  api.loadFromJSON({
    cmi: modern
      ? {
          ...cmi,
          learner_id: learner,
          learner_name: "学员",
          entry,
          mode,
          session_time: "PT0S",
          exit: "",
        }
      : {
          ...cmi,
          core: {
            ...cmi.core,
            student_id: learner,
            student_name: "学员",
            entry,
            lesson_mode: mode,
            session_time: "00:00:00",
            exit: "",
          },
        },
  });
  let started = false,
    last = "",
    timer;
  function save() {
    if (!started || review) return;
    const data = api.renderCMIToJSONObject();
    const raw = JSON.stringify(data);
    if (last !== raw) {
      last = raw;
      send("snapshot", data);
    }
  }
  port.onmessage = () => {
    save();
    send("flushed");
  };
  api.on(modern ? "Initialize" : "LMSInitialize", () => {
    started = true;
    send("started");
  });
  api.on(modern ? "Commit Terminate" : "LMSCommit LMSFinish", () =>
    queueMicrotask(save),
  );
  api.on(modern ? "SetValue" : "LMSSetValue", (key) => {
    clearTimeout(timer);
    timer = setTimeout(save, /status|score/.test(key) ? 100 : 1000);
  });
  setInterval(save, 15000);
  document.addEventListener("visibilitychange", save);
  addEventListener("pagehide", save);
  const frame = document.createElement("iframe");
  frame.title = "课件";
  frame.allowFullscreen = true;
  let active = 0;
  function activity() {
    if (Date.now() - active > 1500) {
      send("activity");
      active = Date.now();
    }
  }
  function observe(doc) {
    if (!doc) return;
    for (const type of [
      "pointerdown",
      "pointermove",
      "keydown",
      "wheel",
      "touchstart",
      "timeupdate",
    ])
      doc.addEventListener(type, activity, true);
    doc.addEventListener(
      "load",
      (e) => {
        if (e.target.tagName === "IFRAME") observe(e.target.contentDocument);
      },
      true,
    );
    for (const child of doc.querySelectorAll("iframe"))
      observe(child.contentDocument);
  }
  frame.onload = () => observe(frame.contentDocument);
  frame.src = "files/" + config.entry;
  document.body.append(frame);
}
window.addEventListener("message", connect);
parent.postMessage("scorm-ready", config.origin);
