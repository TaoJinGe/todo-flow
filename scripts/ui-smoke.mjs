// UI 冒烟测试：通过 WebView2 CDP 驱动真实桌面界面。
// 使用方式：
//   1. TF_DEBUG_CDP=1 启动 bin/todoflow.exe
//   2. node scripts/ui-smoke.mjs
// 退出码 0 表示全部断言通过。
const DEBUG_URL = "http://127.0.0.1:9222/json/list";

async function connect() {
  const targets = await (await fetch(DEBUG_URL)).json();
  const page = targets.find((t) => t.type === "page");
  if (!page) throw new Error("未找到 WebView2 页面，请确认已设置 TF_DEBUG_CDP=1");
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    ws.onopen = resolve;
    ws.onerror = () => reject(new Error("CDP 连接失败"));
  });
  let seq = 0;
  const pending = new Map();
  const errors = [];
  ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    if (message.id && pending.has(message.id)) {
      pending.get(message.id)(message);
      pending.delete(message.id);
    } else if (message.method === "Runtime.exceptionThrown") {
      errors.push(message.params?.exceptionDetails?.text ?? "unknown");
    }
  };
  const send = (method, params = {}) =>
    new Promise((resolve) => {
      const id = ++seq;
      pending.set(id, resolve);
      ws.send(JSON.stringify({ id, method, params }));
    });
  await send("Runtime.enable");
  const evaluate = async (expression) => {
    const result = await send("Runtime.evaluate", {
      expression,
      returnByValue: true,
      awaitPromise: true,
    });
    if (result.result?.exceptionDetails) {
      throw new Error(result.result.exceptionDetails.text ?? "脚本执行失败");
    }
    return result.result?.result?.value;
  };
  return { ws, evaluate, errors };
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

const failures = [];
function check(name, condition, detail = "") {
  if (condition) {
    console.log(`PASS  ${name}`);
  } else {
    failures.push(name + (detail ? ` (${detail})` : ""));
    console.log(`FAIL  ${name}${detail ? ` (${detail})` : ""}`);
  }
}

async function main() {
  const { ws, evaluate, errors } = await connect();
  await sleep(600);

  const text = () => evaluate("document.body.innerText");
  const goto = async (hash) => {
    await evaluate(`location.hash = ${JSON.stringify(hash)}`);
    await sleep(900);
  };
  const setSelect = async (aria, value) =>
    evaluate(`
      (() => {
        const el = document.querySelector('select[aria-label="${aria}"]');
        if (!el) return false;
        el.value = ${JSON.stringify(value)};
        el.dispatchEvent(new Event("change", { bubbles: true }));
        return true;
      })()
    `);

  check("应用已加载真实界面", await evaluate("Boolean(document.querySelector('#app')) && document.body.innerText.length > 0"));

  const routes = [
    { hash: "#/today", expect: "新建任务", name: "今天视图" },
    { hash: "#/calendar", expect: "农历", name: "日历视图" },
    { hash: "#/quadrant", expect: "重要且紧急", name: "四象限视图" },
    { hash: "#/focus", expect: "番茄钟", name: "专注视图" },
    { hash: "#/habits", expect: "新建习惯", name: "习惯视图" },
    { hash: "#/stats", expect: "最近 30 天趋势", name: "统计视图" },
    { hash: "#/trash", expect: "清空回收站", name: "回收站视图" },
    { hash: "#/settings/data", expect: "数据库路径", name: "设置-数据管理" },
    { hash: "#/settings/sync", expect: "服务器地址", name: "设置-账号与同步" },
    { hash: "#/settings/shortcuts", expect: "呼出 / 隐藏主界面", name: "设置-快捷键" },
    { hash: "#/settings/appearance", expect: "强调色", name: "设置-外观" },
  ];

  for (const route of routes) {
    await goto(route.hash);
    const content = await text();
    check(route.name, content.includes(route.expect), `未找到「${route.expect}」`);
  }

  // 语言切换：常规页的下拉框切换到 English，再切回简体中文。
  await goto("#/settings/general");
  check("语言下拉存在", (await setSelect("general.language", "en")) === true);
  await sleep(1200);
  const englishText = await text();
  check("界面切换为英文", englishText.includes("Settings") && englishText.includes("Today"), englishText.slice(0, 60));
  check("语言切回中文", (await setSelect("general.language", "zh-CN")) === true);
  await sleep(1200);
  check("界面恢复中文", (await text()).includes("设置"));

  // 主题切换：外观页主题下拉切换深色并恢复跟随系统。
  await goto("#/settings/appearance");
  check("主题下拉存在", (await setSelect("appearance.theme", "dark")) === true);
  await sleep(800);
  check("主题切换为深色", (await evaluate("document.documentElement.dataset.theme")) === "dark");
  await setSelect("appearance.theme", "system");
  await sleep(600);

  // 侧栏折叠按钮存在且可点击。
  const toggled = await evaluate(`
    (() => {
      const el = [...document.querySelectorAll("button")].find((node) => (node.title || "").includes("收起侧栏"));
      if (!el) return false;
      el.click();
      return true;
    })()
  `);
  check("侧栏折叠按钮可用", toggled === true);
  await sleep(300);
  await evaluate(`
    (() => {
      const el = [...document.querySelectorAll("button")].find((node) => (node.title || "").includes("展开"));
      if (el) el.click();
    })()
  `);

  // 看板 / 列表切换（真实渲染列与行）
  await goto("#/today");
  const boardClicked = await evaluate(`
    (() => {
      const el = [...document.querySelectorAll("button")].find((node) => (node.title || "") === "看板");
      if (!el) return false; el.click(); return true;
    })()
  `);
  await sleep(900);
  check("切换到看板", boardClicked === true && (await evaluate('document.querySelectorAll(".column").length')) > 0);
  const listClicked = await evaluate(`
    (() => {
      const el = [...document.querySelectorAll("button")].find((node) => (node.title || "") === "列表");
      if (!el) return false; el.click(); return true;
    })()
  `);
  await sleep(700);
  check("切换回列表", listClicked === true && (await evaluate('document.querySelectorAll(".row").length')) > 0);

  // 任务闭环：快速添加 → 出现在列表 → 打开详情 → 勾选完成 → 取消完成。
  await goto("#/today");
  const taskTitle = "UI 自动化任务";
  await evaluate(`
    (() => {
      const el = [...document.querySelectorAll("button")].find((node) => node.textContent.includes("新建任务"));
      if (el) el.click();
    })()
  `);
  await sleep(700);
  const filled = await evaluate(`
    (() => {
      const input = [...document.querySelectorAll("input[type=text]")]
        .find((node) => node.placeholder && node.placeholder.includes("要做什么"));
      if (!input) return false;
      const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set;
      setter.call(input, ${JSON.stringify(taskTitle)});
      input.dispatchEvent(new Event("input", { bubbles: true }));
      return true;
    })()
  `);
  check("快速添加输入框可用", filled === true);
  await evaluate(`
    (() => {
      const modal = document.querySelector(".modal");
      const el = modal && [...modal.querySelectorAll("button")].find((node) => node.textContent.trim() === "今天");
      if (el) el.click();
    })()
  `);
  await sleep(300);
  await evaluate(`
    (() => {
      const modal = document.querySelector(".modal");
      const el = modal && [...modal.querySelectorAll("button")].find((node) => node.textContent.trim() === "添加");
      if (el) el.click();
    })()
  `);
  await sleep(1300);
  check("任务出现在今日列表", (await text()).includes(taskTitle));

  const openedDetail = await evaluate(`
    (() => {
      const rows = [...document.querySelectorAll(".row, .card")];
      const row = rows.find((node) => node.textContent.includes(${JSON.stringify(taskTitle)}));
      if (!row) return false;
      row.click();
      return true;
    })()
  `);
  check("可打开任务详情", openedDetail === true);
  await sleep(900);
  const detailText = await text();
  check("详情包含备注字段", detailText.includes("备注"));

  const completed = await evaluate(`
    (() => {
      const title = document.querySelector(".title-input");
      if (!title) return false;
      const panel = title.closest(".detail");
      const box = panel && panel.querySelector(".checkbox");
      if (!box) return false;
      box.click();
      return true;
    })()
  `);
  check("详情可勾选完成", completed === true);
  await sleep(900);
  check("完成后标题标记为已完成", (await evaluate('Boolean(document.querySelector(".title-input.done"))')) === true);
  // 恢复未完成，避免留下测试状态。
  await evaluate(`
    (() => {
      const panel = document.querySelector(".title-input")?.closest(".detail");
      const box = panel && panel.querySelector(".checkbox");
      if (box) box.click();
    })()
  `);
  await sleep(600);
  await evaluate(`
    (() => {
      const el = [...document.querySelectorAll("button")].find((node) => (node.title || "") === "关闭");
      if (el) el.click();
    })()
  `);

  check("运行期间无未捕获异常", errors.length === 0, errors.join("; "));

  ws.close();
  console.log(`\n结果：${failures.length === 0 ? "全部通过" : `${failures.length} 项失败`}`);
  if (failures.length > 0) {
    console.log(failures.join("\n"));
    process.exit(1);
  }
}

main().catch((error) => {
  console.error("UI 冒烟测试失败:", error);
  process.exit(1);
});