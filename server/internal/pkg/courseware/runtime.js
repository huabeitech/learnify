// One trusted runtime for sandboxed editing and SCORM 2004. Author text never becomes markup.
const $ = (q) => document.querySelector(q);
function node(tag, text, cls) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}
function button(text, click, cls) {
  const b = node("button", text, cls);
  b.onclick = click;
  return b;
}
function findAPI() {
  let w = window;
  try {
    for (let n = 0; n < 12; n++) {
      if (w.API_1484_11) return w.API_1484_11;
      if (w === w.parent) break;
      w = w.parent;
    }
  } catch {}
  return null;
}
const embedded = $("#lesson");
const api = embedded ? null : findAPI();
const initialized = api && String(api.Initialize("")) === "true";
const review = initialized && api.GetValue("cmi.mode") === "review";
const start = Date.now();
const labels = {
  goals: "学习目标",
  steps: "操作步骤",
  summary: "知识回顾",
  compare: "对比学习",
  cards: "知识卡片",
  notice: "重点提示",
  article: "图文讲解",
  scenario: "情景选择",
  practice: "单选练习",
  judgment: "判断练习",
  single: "单选题",
  multiple: "多选题",
  boolean: "判断题",
  hotspot: "线索探索",
  flip: "翻卡学习",
};
const quiz = (p) => ["single", "multiple", "boolean"].includes(p.kind);
const practice = (p) => ["scenario", "practice", "judgment"].includes(p.kind);
const matches = (p, a) =>
  p.items.every((item, i) => item.correct === a.includes(i));
function run({ course: c, images, at }) {
  const pages = c.pages,
    tests = pages.filter(quiz),
    end = pages.length + 1;
  document.title = c.title;
  document.body.className = c.theme;
  let s = { page: at || 0, answers: [], graded: false };
  if (initialized) {
    try {
      const old = JSON.parse(api.GetValue("cmi.suspend_data"));
      if (
        old &&
        Number.isInteger(old.page) &&
        old.page >= 0 &&
        old.page <= end &&
        Array.isArray(old.answers)
      )
        s = old;
    } catch {}
  }
  const selections = (p) => s.answers[pages.indexOf(p)] || [];
  const correct = () => tests.filter((p) => matches(p, selections(p))).length;
  const score = () =>
    tests.length ? Math.round((correct() / tests.length) * 100) : 100;
  const passed = () => s.graded && (!tests.length || score() >= c.passing);
  function save() {
    if (!initialized || review) return;
    const set = (key, v) => api.SetValue("cmi." + key, String(v));
    set("location", s.page);
    set("suspend_data", JSON.stringify(s));
    set("session_time", "PT" + Math.floor((Date.now() - start) / 1000) + "S");
    set("exit", passed() ? "normal" : "suspend");
    set("progress_measure", Math.min(s.page / end, 1).toFixed(4));
    if (tests.length && s.graded) {
      set("score.min", 0);
      set("score.max", 100);
      set("score.raw", score());
      set("score.scaled", score() / 100);
    }
    set(
      "success_status",
      !s.graded || !tests.length ? "unknown" : passed() ? "passed" : "failed",
    );
    set("completion_status", passed() ? "completed" : "incomplete");
    api.Commit("");
  }
  window.addEventListener(
    "pagehide",
    () => {
      if (initialized) {
        save();
        api.Terminate("");
      }
    },
    { once: true },
  );
  function show(page) {
    s.page = page;
    if (page === end) s.graded = true;
    save();
    paint();
  }
  const main = $("main"),
    head = $("header"),
    foot = $("footer");
  function picture(ref) {
    if (ref && images[ref]) {
      const image = node("img");
      image.src = images[ref];
      image.alt = "教学插图";
      return image;
    }
    const art = node("div", null, "art");
    const symbol =
      c.theme === "green"
        ? "M14 38Q6 14 49 9Q50 49 14 38L38 20M14 38L7 49"
        : c.theme === "safety"
          ? "M30 6 56 52H4ZM30 22V33M30 42v1"
          : c.theme === "business"
            ? "M8 50V30M23 50V20M38 50V27M53 50V9"
            : "M30 6 7 15v12Q8 45 30 55 52 45 53 27V15ZM19 29l8 8 14-16";
    art.innerHTML =
      '<div class="orb"><svg viewBox="0 0 60 60" aria-hidden="true"><path fill="none" stroke="white" stroke-linecap="round" stroke-linejoin="round" stroke-width="4" d="' +
      symbol +
      '"/></svg></div><i>✓</i><i>✦</i>';
    return art;
  }
  function paint(focus = -1) {
    if (embedded) window.parent.postMessage({ coursePage: s.page }, "*");
    const n = s.page,
      p = pages[n - 1],
      a = p ? selections(p) : [];
    const section = node("section");
    head.replaceChildren(
      node("b", "◈　" + (n ? c.title : "互动课堂")),
      node(
        "span",
        review
          ? "复习模式"
          : n === 0
            ? "约 " + c.minutes + " 分钟"
            : p
              ? labels[p.kind]
              : "学习报告",
      ),
    );
    main.replaceChildren(section);
    foot.replaceChildren();
    foot.hidden = !n;
    if (focus < 0) {
      main.scrollTop = 0;
      section.classList.add("enter");
    }
    if (!n) {
      section.classList.add("split");
      const left = node("div");
      left.append(
        node("small", "学习指南  /  " + pages.length + " 页"),
        node("h1", c.title),
        node("p", c.subtitle),
        node(
          "p",
          tests.length
            ? tests.length + " 道测验题　·　" + c.passing + " 分通过"
            : "学完全部页面即可完成",
        ),
        button("开始学习　→", () => show(1), "primary"),
      );
      section.append(left, picture(c.cover));
      return;
    }
    if (!p) {
      section.classList.add("split");
      const summary = node("div", null, "center");
      summary.append(
        node("strong", tests.length ? score() + " 分" : "✓", "score"),
        node("h2", passed() ? "恭喜，学习完成！" : "再试一次吧"),
        node(
          "p",
          tests.length
            ? "答对 " +
                correct() +
                " / " +
                tests.length +
                " 题　·　" +
                c.passing +
                " 分通过"
            : "已学完全部内容",
        ),
      );
      const answers = node("div", null, "panel");
      answers.append(node("h3", tests.length ? "答案回顾" : "学习回顾"));
      for (const page of tests.length ? tests : pages) {
        const d = node("details"),
          list = page.items || [];
        d.append(
          node(
            "summary",
            (tests.length
              ? matches(page, selections(page))
                ? "✓ "
                : "✕ "
              : "") + page.title,
          ),
          node("p", page.text),
        );
        for (const [i, it] of list.entries())
          d.append(
            node(
              "p",
              (tests.length
                ? (it.correct ? "正确 · " : "") +
                  (selections(page).includes(i) ? "已选 · " : "")
                : "") +
                it.text +
                "　" +
                it.feedback,
            ),
          );
        answers.append(d);
      }
      section.append(summary, answers);
      foot.append(
        button("回顾课程", () => show(0)),
        passed()
          ? node("b", "已完成，可关闭课件")
          : button(
              "重新测验",
              () => {
                for (const t of tests) s.answers[pages.indexOf(t)] = [];
                s.graded = false;
                show(pages.indexOf(tests[0]) + 1);
              },
              "primary",
            ),
      );
      return;
    }
    const intro = node("div"),
      body = node("div", null, "panel " + p.kind);
    section.classList.add("split");
    intro.append(
      node("small", labels[p.kind] + "　/　" + String(n).padStart(2, "0")),
      node("h2", p.title),
      node("p", p.text),
    );
    if (p.image) intro.append(picture(p.image));
    section.append(intro, body);
    const items = p.items || [];
    let ready = true;
    if (p.kind === "article" || p.kind === "notice") {
      body.replaceWith(
        intro.lastChild.tagName === "IMG" ? intro.lastChild : picture(),
      );
    } else if (quiz(p) || practice(p) || ["flip", "hotspot"].includes(p.kind)) {
      const reveal = ["flip", "hotspot"].includes(p.kind);
      const multi = p.kind === "multiple";
      body.append(
        node(
          "small",
          reveal
            ? "点击各项查看说明"
            : multi
              ? "请选择所有正确项"
              : practice(p)
                ? "选择行动，查看反馈"
                : "请选择一项",
        ),
      );
      items.forEach((item, i) => {
        const selected = a.includes(i);
        const b = button(
          (selected ? "✓　" : String.fromCharCode(65 + i) + "　") + item.text,
          () => {
            s.answers[n - 1] = reveal
              ? [...new Set([...a, i])]
              : multi
                ? selected
                  ? a.filter((x) => x !== i)
                  : [...a, i]
                : [i];
            save();
            paint(i);
          },
          selected ? "chosen" : "",
        );
        b.disabled = quiz(p) && s.graded;
        b.setAttribute("aria-pressed", selected);
        body.append(b);
        if (selected && (reveal || practice(p)))
          body.append(
            node("p", item.feedback, reveal || item.correct ? "ok" : "warn"),
          );
      });
      ready = reveal
        ? a.length === items.length
        : practice(p)
          ? matches(p, a)
          : a.length > 0;
    } else {
      for (const [i, item] of items.entries()) {
        const d = node("div", null, "point");
        d.append(
          node("b", String(i + 1).padStart(2, "0") + "　" + item.text),
          node("p", item.feedback),
        );
        body.append(d);
      }
    }
    if (focus >= 0)
      body.querySelectorAll("button")[focus]?.focus({ preventScroll: true });
    const next = button(
      (n === end - 1 ? (tests.length ? "提交测验" : "完成学习") : "下一页") +
        "　→",
      () => show(n + 1),
      "primary",
    );
    next.disabled = !ready;
    const bar = node("progress");
    bar.max = pages.length;
    bar.value = n;
    foot.append(
      button("←　上一页", () => show(n - 1)),
      bar,
      node("span", n + " / " + pages.length),
      next,
    );
  }
  if (embedded) {
    window.addEventListener("message", (e) => {
      const n = e.data?.jump;
      if (
        e.source === window.parent &&
        Number.isInteger(n) &&
        n >= 0 &&
        n <= pages.length
      )
        show(n);
    });
    document.addEventListener("mouseup", () =>
      window.parent.postMessage(
        { excerpt: window.getSelection()?.toString().trim().slice(0, 300) },
        "*",
      ),
    );
  }
  paint();
  save();
}
if (embedded)
  run({ ...JSON.parse(embedded.textContent), at: Number(window.name) || 0 });
else
  fetch("course.json")
    .then((r) => r.json())
    .then(run)
    .catch(() => {
      $("main").textContent = "课件加载失败，请重新打开";
    });
