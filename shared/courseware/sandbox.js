// Only this bundled player controls actions and learning state. The model supplies data.
const office = `__OFFICE__`;
const labels = {
  inspect: "隐患巡查",
  desk: "工位操作",
  mail: "邮件识别",
  dialog: "情景对话",
  quiz: "判断练习",
  order: "流程排序",
  sort: "分类练习",
  match: "配对练习",
  cards: "翻卡探索",
  compare: "对比辨析",
  checklist: "行动清单",
  range: "参数实验",
};
const tips = {
  inspect: "点击图中的四处隐患，找齐后继续。",
  desk: "点击工位上的物品，完成离岗操作。",
  mail: "点击发件地址、正文中可疑的内容，找出三处线索。",
  dialog: "选择你的回应，继续对话。",
  quiz: "判断哪种做法更合适。",
  order: "依次点击正确步骤，组合完整流程。",
  sort: "先选物品再选类别，也可以拖入对应类别。",
  match: "选中一项，再点对应的解释或拖动配对。",
  cards: "逐张翻开卡片，查看讲解。",
  compare: "对照两种做法，选择更合适的一项。",
  checklist: "逐项确认，查看操作依据。",
  range: "拖动滑块，再点确认。可用方向键微调。",
};
const spots = [
  [3, 38, 24, 29],
  [69, 72, 27, 20],
  [22, 73, 39, 22],
  [51, 50, 22, 20],
  [42, 11, 26, 24],
  [82, 12, 16, 50],
  [28, 8, 11, 19],
];
const esc = (v) =>
  String(v ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
const btn = (id, text, cls = "", attrs = "") =>
  `<button data-action="${id}" class="${cls}" ${attrs}>${text}</button>`;
const root = document.getElementById("app");
function start(port, { course, initial, steps, inspect }) {
  const scenes = course.scenes,
    total = scenes.reduce((n, t) => n + t.items.length, 0);
  document.body.dataset.theme = course.theme;
  const send = (type, value) => port.postMessage({ type, value });
  const marks = scenes.map((t, i) =>
    t.items.map((_, j) => initial.marks?.[i]?.[j] === true),
  );
  let at =
    Number.isInteger(initial.location) &&
    initial.location >= 0 &&
    initial.location <= scenes.length
      ? initial.location
      : 0;
  let errors = Number.isSafeInteger(initial.errors) ? initial.errors : 0;
  const done = (i) => marks[i].every(Boolean);
  const count = () => marks.flat().filter(Boolean).length;
  let scene,
    items,
    flags,
    cursor,
    selected = -1,
    hint = -1,
    feedback = "",
    mood = "",
    selecting = false,
    value = 50;
  function state() {
    const n = count();
    return {
      location: at,
      marks,
      errors,
      selected,
      value,
      score: n === total ? 100 : Math.floor((n * 100) / total),
      progress: Number((n / total).toFixed(5)),
      done: n === total,
    };
  }
  if (
    Number.isInteger(initial.selected) &&
    initial.selected >= 0 &&
    scenes[at]?.items[initial.selected]
  )
    selected = initial.selected;
  if (
    Number.isInteger(initial.value) &&
    initial.value >= 0 &&
    initial.value <= 100
  )
    value = initial.value;
  function art() {
    if (scene.image)
      return `<img class="art" alt="${esc(scene.art)}" src="data:image/jpeg;base64,${scene.image}">`;
    const shapes = scene.drawing
      ?.map((p) => `<path d="${esc(p.path)}" fill="${esc(p.color)}"/>`)
      .join("");
    return `<svg class="art" viewBox="0 0 240 160" aria-hidden="true">${shapes || '<circle cx="120" cy="80" r="76" fill="#fff" opacity=".14"/><path fill="#c8e9ff" d="M32 62l88-42 88 42-88 45z"/><path fill="#7ee2c2" d="M32 82l88 45 88-45v14l-88 47-88-47z"/><path d="M94 61l18 15 35-33" fill="none" stroke="#164570" stroke-width="9"/>'}</svg>`;
  }
  function banner(title) {
    return `<div class="banner"><strong>${esc(title)}</strong>${art()}</div>`;
  }
  function officeScene() {
    return (
      '<div class="picture">' +
      office +
      spots
        .map(([x, y, w, h], i) =>
          btn(
            "pick" + i,
            "",
            "hot " + (flags[i] ? "hit" : hint === i ? "hint" : ""),
            `aria-label="${["出口", "饮水区地面", "过道", "桌下", "显示器", "绿植", "挂钟"][i]}" style="left:${x}%;top:${y}%;width:${w}%;height:${h}%"`,
          ),
        )
        .join("") +
      "</div>"
    );
  }
  function desk() {
    const paths = [
      "M10 7h80v52H10zM50 59v12m-21 0h42M29 22h42M29 33h25",
      "M25 4h41l15 15v56H25zM66 4v15h15M35 35h34M35 46h34M35 57h19",
      "M10 14h80v56H10zM21 58q13-20 26 0m8-24h25M55 46h18",
    ];
    return (
      '<div class="desk">' +
      items
        .map((x, i) =>
          btn(
            "pick" + i,
            `<svg viewBox="0 0 100 80"><path fill="none" stroke="currentColor" stroke-width="4" d="${flags[i] ? "M20 40l18 17 37-38" : paths[i]}"/></svg>${esc(x.label)}`,
            (i === 0 ? "screen " : "") + (flags[i] ? "secured" : ""),
          ),
        )
        .join("") +
      "</div>"
    );
  }
  function mail() {
    return (
      '<div class="mail"><div class="letter"><div class="label">收件箱　/　模拟邮件</div><h2>' +
      esc(scene.title) +
      "</h2>" +
      items
        .map(
          (v, i) =>
            btn(
              "pick" + i,
              (i === 0 ? "发件人　" : "") + esc(v.label),
              flags[i] ? "mark" : "",
            ) + (i === 0 ? "<small>新同事，你好！</small>" : ""),
        )
        .join("") +
      btn("pick3", "信息服务台 · 自动通知") +
      "</div></div>"
    );
  }
  function choices() {
    if (cursor < 0)
      return '<div class="area">' + banner("本轮已完成") + "</div>";
    let v = items[cursor],
      answers = [v.answer, v.other];
    if ((at + cursor + 1) % 2) answers.reverse();
    const buttons = answers
      .map((a, i) => btn("choice" + i, esc(a), "choice"))
      .join("");
    if (scene.kind === "dialog")
      return (
        '<div class="guest"><div class="dialog"><div class="row">' +
        (scene.image || scene.drawing?.length
          ? art()
          : '<div class="avatar">访</div>') +
        '<b>情境对话</b><small class="right">第 ' +
        (cursor + 1) +
        ' 轮</small></div><p class="bubble">' +
        esc(v.label) +
        '</p><p class="sub">你会怎么回应？</p>' +
        buttons +
        "</div></div>"
      );
    return (
      '<div class="area">' +
      banner(v.label) +
      '<div class="' +
      (scene.kind === "compare" ? "tiles" : "") +
      '">' +
      buttons +
      "</div></div>"
    );
  }
  function range() {
    if (cursor < 0) return '<div class="area">' + banner("实验完成") + "</div>";
    return (
      '<div class="area">' +
      banner(items[cursor].label) +
      '<div class="range">' +
      value +
      '</div><input type="range" aria-label="调整参数" data-action="value" min="0" max="100" step="1" value="' +
      value +
      '">' +
      btn("confirm", "确认数值", "action") +
      "</div>"
    );
  }
  function tiles() {
    const kind = scene.kind,
      pair = kind === "sort" || kind === "match";
    const list = items.map((v, i) =>
      btn(
        "pick" + i,
        (flags[i] ? "✓ " : "") +
          esc(v.label) +
          (flags[i] && kind === "cards"
            ? "<span>" + esc(v.detail) + "</span>"
            : ""),
        "tile " + (flags[i] ? "yes" : selected === i ? "chosen" : ""),
        pair ? 'draggable="true"' : "",
      ),
    );
    if (kind === "order" && cursor >= 0) list.push(list.shift());
    const groups = items
      .map((v, i) =>
        items.findIndex((x) => x.answer === v.answer) === i
          ? btn("group" + i, esc(v.answer), "tile")
          : "",
      )
      .reverse()
      .join("");
    const ordered =
      kind === "order"
        ? '<div class="strip">' +
          (items
            .filter((_, i) => flags[i])
            .map((v) => esc(v.label))
            .join(" → ") || "尚未排列") +
          "</div>"
        : "";
    return (
      '<div class="area">' +
      banner(labels[kind]) +
      ordered +
      '<div class="tiles">' +
      list.join("") +
      "</div>" +
      (pair ? '<div class="group">' + groups + "</div>" : "") +
      "</div>"
    );
  }
  function render() {
    const current = state();
    if (at === scenes.length && !current.done) at = 0;
    if (at === scenes.length) {
      root.innerHTML =
        '<section class="finish"><div class="label">全部任务已完成</div><h1>' +
        esc(course.title) +
        '</h1><div class="score">100 分</div><p>' +
        esc(course.subtitle) +
        "</p><p>完成 " +
        total +
        " 项操作 · 纠正 " +
        errors +
        ' 次</p><div class="tasks">' +
        scenes
          .map((s, i) =>
            btn("go" + i, "✓　" + esc(s.title) + "　›", "task yes"),
          )
          .join("") +
        "</div><small>按最终掌握情况计分，点击任务可回顾。</small></section>";
      return;
    }
    scene = scenes[at];
    items = scene.items;
    flags = marks[at];
    cursor = flags.indexOf(false);
    const kind = scene.kind;
    const board = (
      {
        inspect: officeScene,
        desk,
        mail,
        dialog: choices,
        quiz: choices,
        compare: choices,
        range,
      }[kind] || tiles
    )();
    const note = feedback || (cursor < 0 ? "本场景已完成。" : tips[kind]);
    root.innerHTML = `<header><div class="bar"><b>${esc(course.title)}</b><span class="right">已完成 ${scenes.filter((_, i) => done(i)).length} / ${scenes.length}</span></div></header>
 <main><div class="intro"><div><div class="label">任务 ${String(at + 1).padStart(2, "0")}　/　${labels[kind]}</div><h1>${esc(scene.title)}</h1><p class="sub">${esc(scene.intro)}</p></div><span class="tag">约 ${course.minutes} 分钟</span></div>
 <div class="grid"><div class="panel"><div class="board">${board}</div><div class="foot row"><span>${tips[kind]}</span>${kind === "inspect" && cursor >= 0 ? btn("hint", "给我提示", "help") : ""}</div></div>
 <aside><div class="row"><h2>任务记录</h2><b class="right">${flags.filter(Boolean).length} / ${items.length}</b></div>
 <div class="tasks">${items.map((v, i) => btn("review" + i, "<b>" + (flags[i] ? "✓" : i + 1) + "</b><span>" + (flags[i] ? esc(v.label) : "待完成") + "</span>", "task " + (flags[i] ? "yes" : ""), flags[i] ? "" : "disabled")).join("")}</div>
 <div role="status" class="note ${mood}"><strong>${mood === "warn" ? "再想一想" : mood === "ok" ? "操作正确" : "任务提示"}</strong>${esc(note)}</div>
 ${cursor < 0 ? btn("next", current.done ? "查看学习结果　→" : "继续下一项任务　→", "action") : '<button class="action" disabled>还需完成 ' + flags.filter((v) => !v).length + " 项</button>"}</aside></div>
 <nav class="nav">${scenes.map((s, i) => btn("go" + i, "<i>" + (done(i) ? "✓" : i + 1) + "</i>" + labels[s.kind], done(i) ? "pass" : "", 'aria-current="' + (i === at) + '"')).join("")}</nav></main>`;
  }
  function run(id) {
    const kind = scene?.kind,
      i = Number(id.replace(/^\D+/, ""));
    mood = "";
    feedback = "";
    hint = -1;
    const wrong = (text) => {
      errors++;
      mood = "warn";
      feedback = text;
    };
    const hit = (j) => {
      flags[j] = true;
      mood = "ok";
      feedback = items[j].detail;
      selected = -1;
      value = 50;
    };
    if (id === "next" || id.startsWith("go")) {
      at =
        id === "next"
          ? count() === total
            ? scenes.length
            : scenes.findIndex((_, j) => !done(j))
          : i;
      selected = -1;
      value = 50;
      scrollTo(0, 0);
    } else if (id.startsWith("review")) feedback = items[i].detail;
    else if (id === "hint") {
      hint = cursor;
      feedback = "观察橙色方框中的物品。";
    } else if (id.startsWith("choice")) {
      if (i === (at + cursor + 1) % 2) hit(cursor);
      else wrong(items[cursor].detail);
    } else if (id === "confirm") {
      const target = Number(items[cursor].answer);
      if (value === target) hit(cursor);
      else
        wrong(
          value < target ? "数值偏小，请向右调整。" : "数值偏大，请向左调整。",
        );
    } else if (id.startsWith("group")) {
      if (selected < 0) feedback = "请先选择需要归类或配对的内容。";
      else if (items[selected].answer === items[i].answer) hit(selected);
      else wrong("对应关系不正确，请换一项再试。");
    } else if (id.startsWith("pick")) {
      if (!items[i])
        wrong(
          kind === "mail"
            ? "仅凭落款不能判断真假。"
            : "这里没有本次要找的隐患，请再看一看。",
        );
      else if (flags[i]) feedback = items[i].detail;
      else if (kind === "order" && i !== cursor)
        wrong("顺序还不对，请先找出前置步骤。");
      else if (kind === "sort" || kind === "match") {
        selected = i;
        feedback = "已选中「" + items[i].label + "」，请选择对应项。";
      } else hit(i);
    }
    render();
    send("state", state());
  }
  root.oninput = (e) => {
    if (e.target.dataset.action === "value") {
      value = Number(e.target.value);
      root.querySelector(".range").textContent = value;
    }
  };
  root.onchange = (e) => {
    if (e.target.dataset.action === "value") {
      value = Number(e.target.value);
      send("state", state());
    }
  };
  root.onclick = (e) => {
    const button = e.target.closest("[data-action]");
    if (selecting && scene) {
      selecting = false;
      document.body.classList.remove("selecting");
      send(
        "focus",
        "任务 " +
          (at + 1) +
          "「" +
          scene.title +
          "」：" +
          (button || e.target).textContent.trim().slice(0, 240),
      );
      return;
    }
    if (!button || button.dataset.action === "value") return;
    const id = button.dataset.action;
    run(id);
    if (!steps) {
      if (e.detail === 0)
        root
          .querySelector('[data-action="' + id + '"]')
          ?.focus({ preventScroll: true });
      if (innerWidth <= 950 && feedback && hint < 0)
        root.querySelector("aside .note")?.scrollIntoView({ block: "nearest" });
    }
  };
  root.ondragstart = (e) => {
    if (e.target.draggable)
      e.dataTransfer.setData("text/plain", e.target.dataset.action);
  };
  root.ondragover = (e) => {
    if (e.target.closest(".group")) e.preventDefault();
  };
  root.ondrop = (e) => {
    e.preventDefault();
    const b = e.target.closest(".group button"),
      id = e.dataTransfer.getData("text/plain");
    if (
      b &&
      /^pick[0-7]$/.test(id) &&
      items[+id.slice(4)] &&
      !flags[+id.slice(4)]
    ) {
      selected = +id.slice(4);
      run(b.dataset.action);
    }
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
