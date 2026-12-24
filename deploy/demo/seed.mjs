import { setTimeout as sleep } from "node:timers/promises";

const origin = new URL("/api/v1", process.env.LEARNIFY_API_ORIGIN || "http://server:8080").href;
const admin = {
  username: "admin",
  displayName: "陈老师",
  email: "admin@example.com",
  password: process.env.DEMO_ADMIN_PASSWORD,
};
const learner = {
  username: "learner",
  displayName: "林晓",
  email: "learner@example.com",
  password: process.env.DEMO_LEARNER_PASSWORD,
};

async function request(path, token, body, method) {
  const response = await fetch(origin + path, {
    method: method ?? (body === undefined ? "GET" : "POST"),
    headers: {
      "Content-Type": "application/json",
      ...(token && { Authorization: "Bearer " + token }),
    },
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(10000),
  });
  const result = await response.json();
  if (!response.ok || result.code !== 0) {
    throw new Error(path + " " + response.status + " " + result.message);
  }
  return result.data;
}

async function session(scope, { email, password }, action) {
  const path = "/" + scope + "/auth";
  const { accessToken } = await request(path + "/login", null, {
    email,
    password,
  });
  try {
    await action((route, body) =>
      request("/" + scope + route, accessToken, body),
    );
  } finally {
    await request(path + "/logout", accessToken, {});
  }
}

const paragraph = (text) => ({
  schemaVersion: 1,
  doc: {
    type: "doc",
    content: [{ type: "paragraph", content: [{ type: "text", text }] }],
  },
});

function question(stem, options, correct, explanation) {
  return {
    kind: "single_choice",
    stem: paragraph(stem),
    explanation: paragraph(explanation),
    options: options.map((text, i) => ({
      clientId: i + 1,
      content: paragraph(text),
    })),
    answerKey: { optionIds: [correct] },
  };
}

async function seed(api) {
  await api("/users", learner);
  const course = await api("/training/courses", {
    title: "新员工入职指南 · 开好第一次项目会",
    summary: "从发出邀请到跟进分工，练习把一次项目讨论变成可执行的行动清单。",
    introduction:
      "<p>加入团队的第一周，你需要组织一场新品发布会的筹备会。用三个步骤，帮助大家带着问题来，带着明确的分工离开。</p>",
    lessons: [
      {
        title: "会前 · 写一封有用的邀请",
        kind: "text",
        content:
          "<h2>先写清楚要做的决定</h2><p>把「周三聊一下发布会」改成「周三 10:00 至 10:30，确定发布会场地与预算」。收到邀请的人就知道该提前准备什么。</p><h2>给参会人一份短清单</h2><ul><li>运营带来两个备选场地的报价。</li><li>市场确认预计人数和活动日期。</li><li>财务确认费用上限。</li></ul><p>发出邀请前，检查参会人是否都有权查看附件。</p>",
      },
      {
        title: "会中 · 记录决定与分工",
        kind: "text",
        content:
          "<h2>让行动项可以核对</h2><p>分别记录结论、负责人和截止时间。例如「确定使用 A 厅，林晓在周五 17:00 前提交预订确认单」。散会前，请负责人确认任务。</p>",
      },
      {
        title: "会后 · 跟进未决事项",
        kind: "text",
        content:
          "<h2>把未决事项单独列出来</h2><p>如果设备报价还没收到，写清谁来追踪、下次何时同步。纪要发给相关同事，下一次会议先检查上次的分工。</p>",
      },
    ],
  });
  await api("/training/courses/" + course.courseId + "/publish", {
    updatedAt: course.updatedAt,
  });
  await api("/training/questions", [
    question(
      "哪一条会议邀请最能帮助同事提前准备？",
      ["周三碰一下", "周三确定场地，请带两份报价", "周三讨论近期工作"],
      2,
      "写明会议目标和所需材料，参会人才能有针对性地准备。",
    ),
    question(
      "哪一条行动项可以在会后直接核对？",
      ["林晓周五前提交场地确认单", "大家尽快确认场地", "下次再看"],
      1,
      "可核对的行动项包含负责人、截止时间和交付物。",
    ),
    question(
      "设备报价还没有收到，纪要里应怎样处理？",
      ["按已批准记录", "暂时略过", "列为未决事项，注明跟进人和同步时间"],
      3,
      "区分已决定和待确认的事项，方便跟进。",
    ),
  ]);
  const { items } = await api("/training/questions");
  await api("/training/practices", {
    title: "入职自测 · 项目会议三问",
    questionIds: items.map((item) => item.id),
    audience: { all: true },
    allowStudy: true,
    publish: true,
  });
}

for (let i = 0; ; i++) {
  try {
    const health = await request("/system/health");
    if (health.database === "healthy") break;
  } catch (error) {
    if (i >= 59) throw error;
  }
  if (i >= 59) throw new Error("体验数据库未就绪");
  await sleep(1000);
}

// Never modify an existing organization on restart.
await session(
  "admin",
  {
    email: "platform@example.com",
    password: process.env.DEMO_PLATFORM_PASSWORD,
  },
  async (api) => {
    const { total } = await api("/organizations");
    if (total) {
      console.log("已有组织，保留当前账号和数据，跳过初始化。");
      return;
    }
    const temporary = "Tmp9" + crypto.randomUUID();
    await api("/organizations", {
      code: "demo", name: "青禾体验中心",
      admin: { ...admin, password: temporary },
    });
    const { accessToken } = await request("/org/auth/login", null, {
      email: admin.email, password: temporary,
    });
    // Changing the initial password revokes the bootstrap session.
    await request("/org/auth/password", accessToken, {
      currentPassword: temporary, newPassword: admin.password,
    }, "PUT");
    await session("org", admin, seed);
    await session("org", learner, (api) => api("/auth/me"));
  },
);
