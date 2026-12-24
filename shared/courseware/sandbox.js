const esc = (v) =>
  String(v ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
const root = document.getElementById("app");
const button = (action, text, disabled = false, cls = "") =>
  `<button class="${cls}" data-action="${action}" ${disabled ? "disabled" : ""}>${text}</button>`;
function shuffled(n) {
  const indices = Array.from({ length: n }, (_, i) => i);
  for (let i = n - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [indices[i], indices[j]] = [indices[j], indices[i]];
  }
  return indices;
}

function questionAt(q, depth) {
  for (let i = 0; i < depth && q; i++)
    q = q.options.find((o) => o.correct).followUp;
  return q;
}

function complete(b, s) {
  if (b.range) return s.solved;
  if (b.choice) return !questionAt(b.choice, s.depth);
  if (b.order) return s.ids.length === b.order.length;
  if (b.cards) return s.ids.length === b.cards.length;
  if (b.match) return s.ids.length === b.match.length;
  return true;
}
function renderBlock(b, s) {
  const control = (action, label, disabled, cls) =>
    button(b.id + "." + action, label, disabled, cls);
  const has = (i) => s.ids.includes(i);
  const points = (list) =>
    list
      .map(
        (p) => `<li><strong>${esc(p.title)}</strong><p>${esc(p.body)}</p></li>`,
      )
      .join("");
  if (b.text)
    return `<p class="body">${esc(b.text).replace(/\*\*([^*\n]+)\*\*/g, "<strong>$1</strong>")}</p>`;
  if (b.note) return `<div class="note">${esc(b.note)}</div>`;
  if (b.steps) return `<ol>${points(b.steps)}</ol>`;
  if (b.table) {
    const { headers, rows } = b.table;
    return `<table><thead><tr>${headers.map((h) => `<th>${esc(h)}</th>`).join("")}</tr></thead><tbody>${rows.map((r) => `<tr>${r.map((x, i) => `<td data-title="${esc(headers[i])}">${esc(x)}</td>`).join("")}</tr>`).join("")}</tbody></table>`;
  }
  if (b.cards)
    return (
      '<div class="cards">' +
      b.cards
        .map((p, i) =>
          control(
            "card" + i,
            `<strong>${esc(p.title)}</strong>` +
              (has(i) ? `<p>${esc(p.body)}</p>` : "<small>展开讲解 ＋</small>"),
            has(i),
          ),
        )
        .join("") +
      "</div>"
    );
  if (b.order)
    return (
      "<strong>按执行顺序选择步骤</strong><ol>" +
      points(b.order.slice(0, s.ids.length)) +
      "</ol>" +
      s.order
        .filter((i) => !has(i))
        .map((i) => control("order" + i, esc(b.order[i].title)))
        .join("")
    );
  if (b.range) {
    const r = b.range;
    return (
      `<h2>${esc(r.question)}</h2><label><output>${s.value ?? r.min}</output> ${esc(r.unit)}<input aria-label="${esc(r.question)}" type="range" min="${r.min}" max="${r.max}" value="${s.value ?? r.min}" data-action="${b.id}.value" ${s.solved ? "disabled" : ""}></label><div class="ends"><small>${r.min}</small><small>${r.max}</small></div>` +
      (s.solved ? explain(r, true) : control("confirm", "确认数值"))
    );
  }
  if (b.match) {
    const terms = b.match
      .map((p, i) =>
        control(
          "term" + i,
          esc(p.term) + (has(i) ? `<small>✓ ${esc(p.meaning)}</small>` : ""),
          has(i),
          i === s.selected ? "active" : "",
        ),
      )
      .join("");
    const groups = s.order.filter(
      (i) => b.match.findIndex((p) => p.meaning === b.match[i].meaning) === i,
    );
    const targets = groups
      .map((i) =>
        control(
          "meaning" + i,
          esc(b.match[i].meaning),
          s.selected == null ||
            !b.match.some(
              (p, j) => !has(j) && p.meaning === b.match[i].meaning,
            ),
        ),
      )
      .join("");
    return (
      '<strong>先选一项，再选择对应内容</strong><div class="pairs"><div>' +
      terms +
      "</div><div>" +
      targets +
      "</div></div>"
    );
  }
  const q = questionAt(b.choice, s.depth);
  const history = s.ids
    .map((idx, j) => {
      const prev = questionAt(b.choice, j),
        o = prev.options[idx];
      return `<div class="history"><b>${esc(prev.question)}</b><p>你的选择 · ${esc(o.text)}</p>${explain(o, true)}</div>`;
    })
    .join("");
  if (!q) return history;
  return (
    history +
    (q.speaker ? `<small>${esc(q.speaker)}</small>` : "") +
    `<h2>${esc(q.question)}</h2>` +
    s.order
      .map((i, n) =>
        control(
          "choice" + i,
          `<span>${String.fromCharCode(65 + n)}</span>${esc(q.options[i].text)}`,
        ),
      )
      .join("")
  );
}
function explain(option, ok) {
  return `<div class="${ok ? "ok" : "warn"}">${option.response ? `<p>${esc(option.response)}</p>` : ""}${esc(option.feedback)}</div>`;
}
function figure(visual) {
  const pins = (visual.markers || [])
    .map(
      (m, i) =>
        `<button type="button" class="pin" data-pin="${i}" style="left:clamp(16px,${m.x}%,100% - 16px);top:clamp(16px,${m.y}%,100% - 16px)" aria-label="${esc(m.label)}">${i + 1}</button>`,
    )
    .join("");
  return `<figure><div class="canvas"><div class="picture"><button type="button" class="zoom-image" aria-label="放大或缩小图片" aria-expanded="false"><img alt="${esc(visual.description)}" src="data:image/jpeg;base64,${visual.image}"></button>${pins}</div></div><figcaption role="status">${pins ? "选择图中编号查看说明 · " : ""}点击图片放大</figcaption></figure>`;
}

function start(port, { course, initial, steps, inspect }) {
  document.body.dataset.theme = course.theme;
  const scenes = course.scenes;
  const send = (type, value) => port.postMessage({ type, value });
  let at = initial.location || 0,
    completed = initial.completed || 0,
    errors = initial.errors || 0,
    selecting = false;
  const marks = scenes.map((scene, i) =>
    scene.blocks.map(
      (b, j) =>
        initial.marks?.[i]?.[j] ?? {
          ids: [],
          depth: 0,
          order: shuffled(
            (b.choice?.options || b.order || b.match || []).length,
          ),
        },
    ),
  );
  const notices = new Map();
  function state() {
    const progress = Number((completed / scenes.length).toFixed(5));
    return {
      location: at,
      completed,
      marks,
      errors,
      score: Math.floor(progress * 100),
      progress,
      done: at === scenes.length,
    };
  }
  function render() {
    const scene = scenes[at];
    const bar = `<header><div class="bar"><strong>${esc(course.title)}</strong><small>${Math.min(at + 1, scenes.length)} / ${scenes.length}</small></div><progress value="${completed}" max="${scenes.length}"></progress></header>`;
    if (!scene) {
      root.innerHTML =
        bar +
        `<main><div class="label">学习完成</div><h1>${esc(course.title)}</h1><p>${esc(course.subtitle)}</p><ol>${scenes.map((s) => `<li>${esc(s.goal)}</li>`).join("")}</ol></main>`;
      return;
    }
    const blocks = scene.blocks
      .map(
        (b, i) =>
          `<section data-block="${b.id}">${renderBlock(b, marks[at][i])}<div role="status">${notices.get(b.id) || ""}</div></section>`,
      )
      .join("");
    const ready = scene.blocks.every((b, i) => complete(b, marks[at][i]));
    const v = scene.visual;
    const image = v?.image ? figure(v) : "";
    root.innerHTML =
      bar +
      `<main><div class="label">学习单元 · ${String(at + 1).padStart(2, "0")}</div><h1>${esc(scene.title)}</h1><div class="goal">${esc(scene.goal)}</div><div class="${image ? (v.source ? "reference" : "illustrated") : ""}">${image}<article>${blocks}</article></div><footer>${at ? button("prev", "上一页") : ""}${button("next", ready ? (at + 1 === scenes.length ? "完成学习" : "下一页 →") : "请先完成本页互动", !ready, "next")}</footer></main>`;
  }
  function act(b, s, action) {
    const i = Number(action.match(/\d+$/)?.[0]);
    notices.delete(b.id);
    function wrong(option) {
      errors++;
      notices.set(b.id, explain(option, false));
    }
    if (b.range) {
      const r = b.range;
      if ((s.value ?? r.min) === r.target) s.solved = true;
      else
        wrong({
          feedback:
            (s.value ?? r.min) < r.target
              ? "偏小，请重新计算。"
              : "偏大，请重新计算。",
        });
    } else if (b.choice) {
      const o = questionAt(b.choice, s.depth).options[i];
      if (!o.correct) return wrong(o);
      s.ids.push(i);
      s.depth++;
      s.order = shuffled(o.followUp?.options.length || 0);
    } else if (b.match) {
      if (action.startsWith("term")) {
        s.selected = i;
        return;
      }
      if (b.match[s.selected].meaning !== b.match[i].meaning)
        return wrong({ feedback: "对应关系不匹配，请再比较两项的含义。" });
      s.ids.push(s.selected);
      notices.set(b.id, explain(b.match[s.selected], true));
      delete s.selected;
    } else if (b.order && i !== s.ids.length)
      wrong({ feedback: "还有前置步骤未完成，请再试一次。" });
    else s.ids.push(i);
  }
  root.oninput = ({ target }) => {
    if (target.type === "range")
      target.closest("label").querySelector("output").textContent =
        target.value;
  };
  root.onchange = ({ target }) => {
    if (target.type !== "range") return;
    const section = target.closest("section");
    const index = scenes[at].blocks.findIndex(
      (b) => b.id === section.dataset.block,
    );
    marks[at][index].value = Number(target.value);
    send("state", state());
  };
  root.onclick = (e) => {
    const target = e.target.closest("[data-action]"),
      section = e.target.closest("[data-block]"),
      scene = scenes[at];
    if (!scene) return;
    if (selecting) {
      selecting = false;
      document.body.classList.remove("selecting");
      send(
        "focus",
        `场景 ${scene.id}「${scene.title}」${section ? " 内容块 " + section.dataset.block : ""} · ${e.target.textContent.trim().slice(0, 180)}`,
      );
      return;
    }
    const marker = e.target.closest("[data-pin]");
    if (marker) {
      const m = scene.visual.markers[Number(marker.dataset.pin)];
      marker.closest("figure").querySelector("figcaption").textContent =
        m.label + " · " + m.detail;
      return;
    }
    const zoom = e.target.closest(".zoom-image");
    if (zoom) {
      const expanded = zoom.closest("figure").classList.toggle("zoom");
      zoom.setAttribute("aria-expanded", String(expanded));
      zoom.closest("figure").querySelector("figcaption").textContent = expanded
        ? "再次点击缩小"
        : "点击图片放大";
      zoom.scrollIntoView({ block: "nearest" });
      return;
    }
    if (!target || target.disabled || target.type === "range") return;
    const [id, action] = target.dataset.action.split(".");
    if (!action) {
      at += id === "next" ? 1 : -1;
      completed = Math.max(at, completed);
      notices.clear();
      scrollTo(0, 0);
    } else {
      const j = scene.blocks.findIndex((b) => b.id === id);
      act(scene.blocks[j], marks[at][j], action);
    }
    render();
    if (action) {
      const block = root.querySelector('[data-block="' + id + '"]');
      const focus =
        block.querySelector("button:not(:disabled)") ||
        root.querySelector(".next");
      focus?.focus({ preventScroll: true });
      if (!steps)
        (
          block.querySelector(".warn") ||
          Array.from(block.querySelectorAll(".ok")).at(-1) ||
          block
        ).scrollIntoView({
          block: "nearest",
        });
    }
    send("state", state());
  };
  port.onmessage = (e) => {
    selecting = inspect && e.data.select === true;
    document.body.classList.toggle("selecting", selecting);
  };
  render();
  if (!steps) {
    send("state", state());
    return;
  }
  for (const entry of steps) {
    const [id, v] = entry.split("="),
      target = root.querySelector('[data-action="' + id + '"]');
    if (
      !target ||
      target.disabled ||
      !target.getClientRects().length ||
      document.documentElement.scrollWidth > innerWidth + 4
    )
      throw Error("请检查任务 " + (at + 1) + " 的控件或文字宽度");
    if (v !== undefined) {
      target.value = v;
      target.dispatchEvent(new Event("change", { bubbles: true }));
    } else target.click();
  }
  if (!state().done || state().score !== 100) throw Error("任务未能全部完成");
  send("checked", true);
}
addEventListener("message", function init(e) {
  if (e.source !== parent || !e.ports[0]) return;
  removeEventListener("message", init);
  const launch = () => {
    try {
      start(e.ports[0], e.data);
    } catch (err) {
      e.ports[0].postMessage({ type: "error", value: err.message });
    }
  };
  // A replacement preview frame can receive its channel before layout.
  if (!e.data.steps || (innerWidth > 0 && innerHeight > 0)) return launch();
  window.addEventListener("resize", function ready() {
    if (!innerWidth || !innerHeight) return;
    window.removeEventListener("resize", ready);
    launch();
  });
});
parent.postMessage("learnify-course-ready", "*");
