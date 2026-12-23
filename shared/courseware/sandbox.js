// Only this renderer touches the DOM. Project JavaScript runs in a disposable
// worker with no document, cookies, persistent origin or network permissions.
(() => {
  const root = document.getElementById("app");
  const tags = new Set(
    "section main header footer nav article aside div span b strong em i small mark code pre p blockquote br hr ul ol li h1 h2 h3 h4 h5 h6 table thead tbody tr td th button label input select option output progress meter details summary figure figcaption svg g path rect line circle ellipse polyline polygon text tspan title defs lineargradient radialgradient stop".split(
      " ",
    ),
  );
  const attrs = new Set(
    "id class style role title tabindex hidden disabled aria-label aria-hidden aria-pressed aria-selected aria-live data-action data-drag data-drop data-id data-value value type checked selected min max step placeholder maxlength for width height viewbox preserveaspectratio x y x1 y1 x2 y2 cx cy r rx ry d points fill stroke stroke-width stroke-linecap stroke-linejoin stroke-dasharray stroke-dashoffset opacity fill-opacity transform text-anchor font-size font-weight offset stop-color".split(
      " ",
    ),
  );
  function fragment(html) {
    const tpl = document.createElement("template");
    tpl.innerHTML = html;
    for (const el of tpl.content.querySelectorAll("*")) {
      if (!tags.has(el.localName.toLowerCase())) {
        el.remove();
        continue;
      }
      for (const name of el.getAttributeNames())
        if (!attrs.has(name.toLowerCase())) el.removeAttribute(name);
      if (
        el.localName === "input" &&
        !["range", "number", "checkbox", "text"].includes(el.type)
      )
        el.type = "text";
      if (el.hasAttribute("data-drag")) el.draggable = true;
      if (
        el.hasAttribute("data-action") &&
        !el.matches("button,input,select")
      ) {
        el.setAttribute("role", "button");
        el.setAttribute("tabindex", "0");
      }
    }
    return tpl.content;
  }

  function start(port, { app, initial, check, inspect }) {
    let state = { score: 0, progress: 0, done: false, ...initial },
      waiting = false,
      timer,
      step = 0,
      drag = "",
      selecting = false;
    const send = (type, value) => port.postMessage({ type, value });
    const code =
      '"use strict";\n' +
      app.script +
      '\n;self.onmessage=({data:{s,id,value}})=>{if(id){const result=act(s,id,value);if(result&&typeof result==="object")s=result}const html=render(s);postMessage({html,s:JSON.stringify(s)})}';
    const url = URL.createObjectURL(
      new Blob([code], { type: "text/javascript" }),
    );
    const worker = new Worker(url);
    URL.revokeObjectURL(url);
    const fail = (message) => {
      clearTimeout(timer);
      worker.terminate();
      root.textContent = "无法运行互动课件，请重新加载或联系管理员。";
      send("error", String(message).slice(0, 300));
    };
    const act = (id, value = "") => {
      if (waiting) return;
      waiting = true;
      timer = setTimeout(() => fail("操作超时，请检查循环和计算量"), 3500);
      worker.postMessage({ id, s: state, value });
    };
    worker.onerror = (e) => {
      e.preventDefault();
      fail(e.message + " · app.js " + e.lineno);
    };
    const style = document.createElement("style");
    // Keep fixed flex-panel minimums for wrapping, but never wider than their container.
    style.textContent = app.css.replace(
      /([;{]\s*min-width\s*:\s*)(\d+(?:\.\d+)?(?:px|rem|em))(?=\s*[;}])/gi,
      "$1min($2, 100%)",
    );
    document.head.append(style);
    function test() {
      if (document.documentElement.scrollWidth > innerWidth + 6)
        return fail("在 " + innerWidth + "px 下页面横向溢出");
      if (state.done) {
        if (!step) return fail("首次加载就已完成，应根据实际操作结算");
        if (Number(state.score) < 100)
          return fail("验收路径未达满分，请检查评分与操作序列");
        worker.terminate();
        send("checked", true);
        return;
      }
      const entry = app.test[step++];
      if (!entry)
        return fail(
          "试学路径结束仍未完成，请核对漏掉的操作。最后状态：" +
            JSON.stringify(state).slice(0, 180),
        );
      const [id, ...input] = entry.split("=");
      const visible = Array.from(root.querySelectorAll("[data-action]")).filter(
        (el) =>
          !el.disabled &&
          el.getClientRects().length &&
          getComputedStyle(el).visibility !== "hidden",
      );
      const target =
        visible.find((el) => el.dataset.action === entry) ??
        visible.find((el) => el.dataset.action === id);
      if (!target)
        return fail(
          "第 " +
            step +
            " 步找不到可用操作 " +
            entry +
            "，当前有 " +
            Array.from(
              root.querySelectorAll("[data-action]"),
              (e) => e.dataset.action,
            ).join(","),
        );
      if (target.matches("input,select")) {
        if (target.type === "checkbox")
          target.checked = input.join("=") !== "false";
        else target.value = input.join("=");
        target.dispatchEvent(new Event("change", { bubbles: true }));
      } else target.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    }
    worker.onmessage = ({ data }) => {
      if (!waiting) return;
      waiting = false;
      clearTimeout(timer);
      try {
        if (
          typeof data.html !== "string" ||
          !data.html.trim() ||
          data.html.length > 250000 ||
          typeof data.s !== "string" ||
          new TextEncoder().encode(data.s).length > 16384
        )
          throw Error("界面为空、输出过大或状态超过 16 KiB");
        state = JSON.parse(data.s);
        if (!state || Array.isArray(state) || typeof state !== "object")
          throw Error("状态必须为对象");
        for (const [key, max] of [
          ["score", 100],
          ["progress", 1],
        ])
          if (
            key in state &&
            (!Number.isFinite(state[key]) || state[key] < 0 || state[key] > max)
          )
            throw Error("无效的学习数据 " + key);
        if (
          (state.done !== undefined && typeof state.done !== "boolean") ||
          (state.done && (state.progress !== 1 || state.score === undefined))
        )
          throw Error("完成时需要 done=true、progress=1 和 score");
        const active = document.activeElement?.dataset.action;
        root.replaceChildren(fragment(app.html + data.html));
        if (active)
          Array.from(root.querySelectorAll("[data-action]"))
            .find((el) => el.dataset.action === active)
            ?.focus({ preventScroll: true });
        if (check) setTimeout(test, 40);
        else send("state", state);
      } catch (e) {
        fail(e.message);
      }
    };
    port.onmessage = ({ data }) => {
      if (inspect) {
        selecting = data.select === true;
        document.body.style.cursor = selecting ? "crosshair" : "";
      }
    };
    root.onclick = (e) => {
      const el = e.target.closest("[data-action]");
      if (selecting) {
        e.preventDefault();
        send("focus", (el || e.target).outerHTML.slice(0, 240));
        return;
      }
      if (el && !el.matches("input,select") && !el.disabled)
        act(
          el.dataset.action,
          el.dataset.value ||
            el.getAttribute("value") ||
            el.dataset.action.split("=").slice(1).join("="),
        );
    };
    root.onkeydown = (e) => {
      if (
        ["Enter", " "].includes(e.key) &&
        e.target.dataset.action &&
        !e.target.matches("input,select,button")
      ) {
        e.preventDefault();
        e.target.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      }
    };
    root.onchange = (e) => {
      if (e.target.dataset.action)
        act(
          e.target.dataset.action,
          e.target.type === "checkbox"
            ? String(e.target.checked)
            : e.target.value,
        );
    };
    root.ondragstart = (e) => {
      drag = e.target.closest("[data-drag]")?.dataset.drag || "";
      if (drag) e.dataTransfer.setData("text/plain", drag);
    };
    root.ondragover = (e) => {
      if (drag) e.preventDefault();
    };
    root.ondrop = (e) => {
      e.preventDefault();
      const target = e.target.closest("[data-drop]");
      if (drag && target) act(target.dataset.drop, drag);
      drag = "";
    };
    root.ondragend = () => {
      drag = "";
    };
    act("");
  }
  addEventListener("message", function init(e) {
    if (e.source !== parent || !e.ports[0]) return;
    removeEventListener("message", init);
    try {
      start(e.ports[0], e.data);
    } catch (error) {
      e.ports[0].postMessage({ type: "error", value: error.message });
    }
  });
  parent.postMessage("learnify-app-ready", "*");
})();
