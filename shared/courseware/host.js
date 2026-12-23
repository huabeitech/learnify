// This trusted host owns the SCORM API. The isolated renderer receives structured data only.
(() => {
  const { course, source, steps } = JSON.parse(
    document.getElementById("project").textContent,
  );
  const frame = document.querySelector("iframe"),
    retry = document.querySelector("aside");
  const start = Date.now();
  let api,
    state = {},
    channel,
    ended = false;
  if (!source) {
    for (let p = window, i = 0; i < 12; i++) {
      try {
        if (p.API_1484_11) {
          api = p.API_1484_11;
          break;
        }
        if (p === p.parent) break;
        p = p.parent;
      } catch {
        break;
      }
    }
  }
  function fail(message) {
    if (source) parent.postMessage({ type: "error", value: message }, "*");
    else {
      frame.hidden = true;
      retry.hidden = false;
      retry.textContent = message;
    }
  }
  if (api) {
    if (api.Initialize("") !== "true")
      return fail("学习环境初始化失败，请重新进入");
    try {
      state = JSON.parse(api.GetValue("cmi.suspend_data")) || {};
    } catch {}
  }
  const review = api && api.GetValue("cmi.mode") === "review";
  function set(key, value) {
    if (api.SetValue("cmi." + key, String(value)) !== "true")
      throw Error("保存学习状态失败，请重新进入");
  }
  function save() {
    const done = state.done === true;
    retry.hidden = !done || state.score >= course.passing || review || !!source;
    frame.style.height = retry.hidden ? "100%" : "calc(100% - 48px)";
    if (!api || review || ended) return;
    try {
      set("suspend_data", JSON.stringify(state));
      set("location", String(state.location || "").slice(0, 200));
      set("progress_measure", state.progress || 0);
      set("session_time", "PT" + Math.floor((Date.now() - start) / 1000) + "S");
      set("exit", done ? "normal" : "suspend");
      set("score.min", 0);
      set("score.max", 100);
      set("score.raw", state.score || 0);
      set("score.scaled", (state.score || 0) / 100);
      set(
        "success_status",
        done
          ? state.score >= course.passing
            ? "passed"
            : "failed"
          : "unknown",
      );
      set("completion_status", done ? "completed" : "incomplete");
      if (api.Commit("") !== "true") throw Error("提交进度失败，请稍后重试");
    } catch (e) {
      fail(e.message);
    }
  }
  function load() {
    channel?.close();
    if (source) frame.srcdoc = source;
    else frame.src = "learnify-sandbox.html";
  }
  const check = source && window.name === "check";
  if (source && window.name.startsWith("state:")) {
    try {
      state = JSON.parse(window.name.slice(6));
    } catch {}
  }
  addEventListener("message", (e) => {
    if (source && e.source === parent && e.data?.select !== undefined)
      channel?.postMessage({ select: e.data.select });
    if (
      e.source !== frame.contentWindow ||
      e.origin !== "null" ||
      e.data !== "learnify-course-ready"
    )
      return;
    const port = new MessageChannel();
    channel = port.port1;
    channel.onmessage = ({ data }) => {
      if (source) parent.postMessage(data, "*");
      if (data.type === "error" && !source)
        fail("课件运行失败，请联系课程管理员");
      if (data.type === "state" && !check && !review && !state.done) {
        state = data.value;
        save();
      }
    };
    frame.contentWindow.postMessage(
      {
        course,
        initial: state,
        steps: check ? steps : null,
        inspect: !!source,
      },
      "*",
      [port.port2],
    );
  });
  retry.querySelector("button").onclick = () => {
    state = {};
    save();
    load();
  };
  addEventListener("pagehide", () => {
    if (api && !ended) {
      save();
      api.Terminate("");
      ended = true;
    }
  });
  if (state.done) save();
  load();
})();
