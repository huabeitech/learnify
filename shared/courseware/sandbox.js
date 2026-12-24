// Runs in an opaque origin. Keep the port in this closure, away from authored code.
(() => {
  function start(event) {
    if (event.source !== parent || !event.ports[0]) return;
    removeEventListener("message", start);
    const port = event.ports[0];
    const { course, initial } = event.data;
    const report = (value) =>
      port.postMessage({ type: "error", value: String(value).slice(0, 240) });
    addEventListener("error", (e) => report(e.message || "资源加载失败"), true);
    addEventListener("unhandledrejection", (e) => report(e.reason));
    addEventListener("securitypolicyviolation", (e) =>
      report("离线课件不能加载 " + e.violatedDirective),
    );
    addEventListener("submit", (e) => e.preventDefault());
    addEventListener(
      "click",
      (e) => {
        const link = e.target.closest?.("a[href]");
        if (link && !link.getAttribute("href").startsWith("#"))
          e.preventDefault();
      },
      true,
    );
    let state = { data: {}, progress: 0, score: 0, done: false, ...initial };
    function publish() {
      const json = JSON.stringify(state);
      if (new TextEncoder().encode(json).length > 60000)
        throw Error("学习状态超过 60KB");
      port.postMessage({ type: "state", value: JSON.parse(json) });
    }
    window.lesson = Object.freeze({
      get state() {
        return state.data;
      },
      get completed() {
        return state.done;
      },
      save(data, progress = state.progress, location = "") {
        if (state.done) return;
        if (!Number.isFinite(progress)) throw Error("进度应为 0 到 1 的数字");
        state = {
          ...state,
          data,
          progress,
          location: String(location).slice(0, 200),
        };
        publish();
      },
      finish(score = 100, data = state.data) {
        if (state.done) return;
        if (!Number.isFinite(score)) throw Error("成绩应为 0 到 100 的数字");
        state = { ...state, data, progress: 1, score, done: true };
        publish();
      },
    });
    const resolve = (text) =>
      text.replace(
        /asset:([a-zA-Z0-9_-]+)/g,
        (_, id) => "data:image/jpeg;base64," + course.assets[id],
      );
    const style = document.createElement("style");
    style.textContent = resolve(course.css);
    document.head.append(style);
    document.body.innerHTML = resolve(course.html);
    const script = document.createElement("script");
    script.textContent = resolve(course.js);
    document.body.append(script);
    publish();
  }
  addEventListener("message", start);
  parent.postMessage("learnify-course-ready", "*");
})();
