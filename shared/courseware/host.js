// This trusted host owns the SCORM API. The isolated renderer receives the authored files through a private port.
(() => {
  const { course, source } = JSON.parse(
    document.getElementById("project").textContent,
  );
  const frame = document.querySelector("iframe"),
    result = document.querySelector("aside"),
    retry = result.querySelector("button");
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
      result.hidden = false;
      retry.hidden = true;
      result.querySelector("span").textContent = message;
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
    result.hidden = !done;
    frame.style.height = done ? "calc(100% - 48px)" : "100%";
    if (done) {
      const passed = state.score >= course.passing;
      retry.hidden = passed || review || !!source;
      result.querySelector("span").textContent =
        (source ? "试学" : "学习") +
        (passed ? "已通过" : "未通过") +
        " · " +
        state.score +
        " 分";
    }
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
    channel = null;
    if (source) frame.srcdoc = source;
    else frame.src = "learnify-sandbox.html";
  }
  addEventListener("message", (e) => {
    if (
      channel ||
      e.source !== frame.contentWindow ||
      e.origin !== "null" ||
      e.data !== "learnify-course-ready"
    )
      return;
    const port = new MessageChannel();
    channel = port.port1;
    channel.onmessage = ({ data }) => {
      if (data?.type === "error") {
        fail("课件运行失败，请重新生成或联系课程管理员");
        return;
      }
      if (data?.type !== "state" || review || state.done || ended) return;
      const v = data.value;
      if (!Number.isFinite(v?.progress) || !Number.isFinite(v?.score)) return;
      state = {
        data: v.data,
        progress: v.done === true ? 1 : Math.max(0, Math.min(1, v.progress)),
        location: String(v.location || "").slice(0, 200),
        score: Math.max(0, Math.min(100, v.score)),
        done: v.done === true,
      };
      save();
    };
    frame.contentWindow.postMessage({ course, initial: state }, "*", [
      port.port2,
    ]);
  });
  retry.onclick = () => {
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
