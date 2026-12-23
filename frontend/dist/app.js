// 与 Go 后端（App 结构体）交互的前端逻辑
const backend = () => window.go.main.App;

const $ = (id) => document.getElementById(id);

const RING_LEN = 2 * Math.PI * 100;
let hintTimer = null;
let tipList = [];

function fmtClock(total) {
  const s = Math.max(0, Math.floor(total || 0));
  const m = Math.floor(s / 60);
  const sec = s % 60;
  return String(m).padStart(2, "0") + ":" + String(sec).padStart(2, "0");
}

function fmtDuration(seconds) {
  const minutes = Math.round((seconds || 0) / 60);
  if (minutes < 60) return minutes + " 分钟";
  const h = Math.floor(minutes / 60);
  return h + " 小时 " + (minutes % 60) + " 分";
}

function showHint(text, ok) {
  const el = $("saveHint");
  el.textContent = text;
  el.className = "hint" + (ok ? " ok" : "");
  if (hintTimer) clearTimeout(hintTimer);
  hintTimer = setTimeout(() => {
    el.textContent = "";
  }, 2600);
}

function render(st) {
  if (!st) return;
  const isBreak = st.phase === "break";
  const ratio = st.total > 0 ? st.remaining / st.total : 0;

  const ring = $("ringFg");
  ring.style.strokeDasharray = String(RING_LEN);
  ring.style.strokeDashoffset = String(RING_LEN * (1 - ratio));
  ring.style.stroke = isBreak ? "#f0b429" : "#35d0a5";

  $("timeText").textContent = fmtClock(st.remaining);
  $("timeText").style.color = isBreak ? "#f4c65c" : "#e8eef7";

  $("subText").textContent = st.paused
    ? "已暂停"
    : st.dndActive
    ? "免打扰中 " + (st.dndText || "")
    : isBreak
    ? "休息中，起来动一动"
    : "距离休息";

  const badge = $("phaseBadge");
  badge.textContent = st.paused ? "已暂停" : isBreak ? "休息中" : "专注中";
  badge.className =
    "badge" + (isBreak ? " warn" : "") + (st.paused ? " muted" : "");

  $("dndBadge").classList.toggle("hidden", !st.dndActive);
  $("tipText").textContent = st.tip || "起身活动，让身体放松一下";

  $("statPomo").textContent = st.pomodoros;
  $("statWork").textContent = fmtDuration(st.workSeconds);
  $("statBreak").textContent = fmtDuration(st.breakSeconds);

  $("btnPause").textContent = st.paused ? "继续计时" : "暂停计时";
  $("btnBreak").disabled = isBreak;
  $("btnSkip").disabled = !isBreak;

  $("brandSub").textContent =
    "专注 " + st.focusMinutes + " 分钟 · 休息 " + st.breakMinutes + " 分钟";

  document.title =
    fmtClock(st.remaining) + " · " + (isBreak ? "休息" : "专注") + " — 休息提醒";
}

function fillForm(cfg) {
  tipList = cfg.tips || [];
  $("focusMinutes").value = cfg.focusMinutes;
  $("breakMinutes").value = cfg.breakMinutes;
  $("overlayEnabled").checked = cfg.overlayEnabled;
  $("notifyEnabled").checked = cfg.notifyEnabled;
  $("allowSkip").checked = cfg.allowSkip;
  $("tipsEnabled").checked = cfg.tipsEnabled;
  $("autoStart").checked = cfg.autoStart;
  $("dndEnabled").checked = cfg.dndEnabled;
  $("dndStart").value = cfg.dndStart || "12:00";
  $("dndEnd").value = cfg.dndEnd || "13:30";
}

function collectForm() {
  return {
    focusMinutes: Number($("focusMinutes").value) || 45,
    breakMinutes: Number($("breakMinutes").value) || 5,
    overlayEnabled: $("overlayEnabled").checked,
    notifyEnabled: $("notifyEnabled").checked,
    allowSkip: $("allowSkip").checked,
    tipsEnabled: $("tipsEnabled").checked,
    autoStart: $("autoStart").checked,
    dndEnabled: $("dndEnabled").checked,
    dndStart: $("dndStart").value || "12:00",
    dndEnd: $("dndEnd").value || "13:30",
    tips: tipList,
  };
}

// Wails 的绑定对象由运行时异步注入，等一下再初始化，避免拿到空表单
function waitForBackend(timeoutMs = 8000) {
  return new Promise((resolve, reject) => {
    const started = Date.now();
    const timer = setInterval(() => {
      if (window.go && window.go.main && window.go.main.App) {
        clearInterval(timer);
        resolve();
      } else if (Date.now() - started > timeoutMs) {
        clearInterval(timer);
        reject(new Error("后端未就绪"));
      }
    }, 50);
  });
}

async function init() {
  try {
    await waitForBackend();
  } catch (err) {
    console.error(err);
    return;
  }

  try {
    const info = await backend().GetInfo();
    $("pathHint").textContent = "配置文件：" + info.configPath;
  } catch (err) {
    console.error(err);
  }

  try {
    const cfg = await backend().GetConfig();
    fillForm(cfg);
  } catch (err) {
    console.error(err);
  }

  try {
    render(await backend().GetState());
  } catch (err) {
    console.error(err);
  }

  if (window.runtime && window.runtime.EventsOn) {
    window.runtime.EventsOn("state", render);
  }

  $("btnPause").onclick = async () => render(await backend().PauseToggle());
  $("btnBreak").onclick = async () => render(await backend().StartBreakNow());
  $("btnSkip").onclick = async () => render(await backend().SkipBreak());
  $("btnHide").onclick = () => backend().HideToTray();

  $("btnReset").onclick = async () => {
    render(await backend().ResetToday());
    showHint("今日统计已重置", true);
  };

  $("btnSave").onclick = async () => {
    const payload = collectForm();
    if (payload.focusMinutes < 1 || payload.focusMinutes > 240) {
      showHint("专注时长需在 1-240 分钟之间");
      return;
    }
    if (payload.breakMinutes < 1 || payload.breakMinutes > 120) {
      showHint("休息时长需在 1-120 分钟之间");
      return;
    }
    try {
      const st = await backend().SaveConfig(payload);
      render(st);
      showHint("设置已保存并生效", true);
    } catch (err) {
      showHint("保存失败：" + err);
    }
  };
}

window.addEventListener("DOMContentLoaded", init);
