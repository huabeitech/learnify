// Runs in an opaque origin. Keep the port in this closure, away from authored code.
(() => {
  function start(event) {
    if (event.source !== parent || !event.ports[0]) return;
    removeEventListener("message", start);
    const port = event.ports[0];
    const { course, initial } = event.data;
    const report = (value) =>
      port.postMessage({ type: "error", value: String(value).slice(0, 240) });
    addEventListener(
      "error",
      (e) => report(e.error?.stack || e.message || "资源加载失败"),
      true,
    );
    addEventListener("unhandledrejection", (e) =>
      report(e.reason?.stack || e.reason),
    );
    addEventListener("securitypolicyviolation", (e) =>
      report("离线课件不能加载 " + e.violatedDirective),
    );
    // Forms stay offline. The sandbox forbids native submission, including
    // its submit event. Preserve validation and local handlers without navigation.
    addEventListener("submit", (e) => e.preventDefault());
    addEventListener("click", (e) => {
      const submitter = e.target.closest?.("button, input");
      const form = submitter?.form;
      if (!form || submitter.type !== "submit" || e.defaultPrevented) return;
      e.preventDefault();
      if (form.noValidate || submitter.formNoValidate || form.reportValidity())
        form.dispatchEvent(
          new SubmitEvent("submit", {
            submitter,
            bubbles: true,
            cancelable: true,
          }),
        );
    });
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
    let render, lifetime;
    let renderCount = 0;

    // Older views bind directly on persistent DOM nodes. Scope plain listeners
    // to the synchronous render call only. Code outside it (including setup
    // after lesson.start) keeps native semantics. Async views get the same
    // signal explicitly so a late binding cannot outlive its own render.
    function draw(next, signal) {
      const proto = EventTarget.prototype;
      const add = proto.addEventListener;
      proto.addEventListener = function (type, listener, options) {
        if (this instanceof AbortSignal || options?.signal)
          return add.call(this, type, listener, options);
        const init =
          typeof options === "boolean" ? { capture: options } : options;
        return add.call(this, type, listener, { ...init, signal });
      };
      try {
        renderCount++;
        return render(next.data, next.done, next.score, signal);
      } finally {
        proto.addEventListener = add;
      }
    }

    // A transition is durable only when its view has rendered. Ignore stale
    // callbacks if the author starts another transition during an async render.
    async function transition(next) {
      if (!render)
        throw Error("课件尚未启动，请先调用 lesson.start 或提供 render 函数");
      const previous = lifetime;
      const current = new AbortController();
      lifetime = current;
      state = next;
      previous?.abort();
      if (current.signal.aborted) return;
      try {
        await draw(next, current.signal);
      } catch (error) {
        current.abort();
        if (lifetime === current || error?.name !== "AbortError") throw error;
        return;
      }
      if (state === next) publish();
    }
    window.lesson = Object.freeze({
      start(initialData, view) {
        if (render || typeof view !== "function")
          throw Error("请提供一个渲染函数并只初始化一次");
        render = view;
        return transition({ ...state, data: initial?.data ?? initialData });
      },
      next(data, progress = state.progress, location = "") {
        if (state.done) return;
        if (!Number.isFinite(progress) || progress < 0 || progress > 1)
          throw Error("进度应为 0 到 1 的数字");
        return transition({
          ...state,
          data,
          progress,
          location: String(location).slice(0, 200),
        });
      },
      complete(data = state.data, earned = 1, possible = 1) {
        if (state.done) return;
        if (
          !Number.isFinite(earned) ||
          !Number.isFinite(possible) ||
          possible <= 0 ||
          earned < 0 ||
          earned > possible
        )
          throw Error("请检查得分和总分");
        return transition({
          ...state,
          data,
          progress: 1,
          score: Math.round((100 * earned) / possible),
          done: true,
        });
      },
      // A click can trigger many renders even when only the last one commits.
      get renderCount() {
        return renderCount;
      },
      // Existing projects can also manage their own rendering.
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
    if (!render) publish();
  }
  addEventListener("message", start);
  parent.postMessage("learnify-course-ready", "*");
})();
