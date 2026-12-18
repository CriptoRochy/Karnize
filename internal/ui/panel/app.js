"use strict";

// Karnize panel. Talks to the local Karnize over /api; every value from it is
// escaped before it goes into the page (custom app names come from config.yaml).

const L = {
  ru: {
    regional: "Региональная среда",
    last_minute: "Последняя минута", traffic: "Анализ трафика", lead_traffic: "Физические сетевые адаптеры Windows · обновление каждые 2 секунды", rx: "Приём", tx: "Отдача", total_rx: "Всего принято", total_tx: "Всего отправлено", traffic_wait: "Ожидание данных адаптеров", auto_update: "Автоустановка релизов GitHub", auto_update_hint: "При включённой проверке обновлений Karnize установит новый релиз и перезапустится.",
    overview: "Обзор", apps: "Приложения", allow: "Разрешено", networks: "Сети", stats: "Статистика",
    happ_routing: "Маршрутизация Happ", lead_happ_routing: "Профиль для импорта в Happ Desktop. По одному домену в строке. Маска *.example.com включает только поддомены. Остальные адреса идут через прокси.",
    router_active: "Системная маршрутизация работает · экспериментальный режим", router_starting: "Служба маршрутизации запускается", router_stopping: "Служба маршрутизации останавливается", router_stopped: "Служба остановлена. Фильтры могут оставаться активными", router_setup: "Для управления экспериментальным системным режимом используйте scripts/system-router.ps1 от администратора.",
    happ_ru_preset: "Добавить российские доменные зоны",
    happ_via: "Через прокси", happ_direct: "Напрямую", happ_block: "Блокировать", happ_generate: "Создать ссылку импорта", happ_link: "Ссылка для импорта в Happ",
    happ_start: "Подключать Happ при запуске Karnize", happ_start_hint: "Открывает сохранённое подключение Happ. Для запуска при входе в Windows включите автозапуск Karnize ниже.",
    vpn_name: "Имя профиля из настроек Windows", vpn_scope: "Общий профиль для всех пользователей", vpn_start: "Подключать при запуске Karnize", vpn_poll: "Интервал проверки (5–600 секунд)", vpn_connected: "Подключено", vpn_disconnected: "Нет подключения", vpn_connecting: "Подключение", vpn_disconnecting: "Отключение", vpn_missing: "Профиль не найден", vpn_unknown: "Статус недоступен", vpn_pending: "Ожидание проверки", vpn_failed: "Попытка подключения не удалась",
    happ_proxy: "Прокси Happ", happ_disabled: "Мониторинг выключен", happ_checking: "Ожидаю первую проверку",
    happ_reachable: "Прокси отвечает", happ_unavailable: "Нет ответа через прокси",
    happ_help: "Введите локальный адрес SOCKS5 или HTTP из Happ Desktop. Пустое поле выключает мониторинг.",
    history: "События", routes: "Наблюдаемые маршруты", no_routes: "Ответов от сервисов пока нет", route_check: "Проверять маршруты до сервисов", credits: "Авторство", settings: "Настройки", about: "О программе",
    lead_overview: "Что сейчас с сетью и защищёнными приложениями",
    lead_apps: "Karnize замораживает выбранные программы, когда сеть или IP не те. У каждой могут быть свои правила.",
    lead_allow: "Где приложениям можно работать. Подходит хоть что-то одно - значит можно.",
    lead_networks: "В доверенных сетях (дом, офис) приложения работают без проверки IP. Сеть узнаётся по её роутеру.",
    lead_stats: "Сколько раз Karnize вмешивался за последние 14 дней",
    lead_history: "Последние события",
    lead_settings: "Изменения сохраняются сразу",
    ip: "IP по данным проверок Karnize", ipv6: "IPv6", dns: "DNS", network: "Сеть", none: "нет", offline: "IP-сервисы не ответили", checking: "проверяю…",
    ipv6_none: "IPv6 нет или он выключен", dns_ok: "та же страна, что у IP", dns_leak: "страна DNS отличается от страны IP",
    h_ok: "Защита включена", h_frozen: "Приложения заморожены", h_blocked: "Приложения закрыты", h_starting: "Проверяю IP…", close_in: "закрою через",
    no_apps: "Защищаемые приложения не запущены", dns_unknown: "не удалось определить",
    trusted_net: "Доверенная сеть", usual_net: "Обычная сеть", unknown_net: "Роутер не виден",
    trust: "Доверять этой сети", allow_ip: "Разрешить этот IP", allow_country: "Разрешить страну", check: "Проверить",
    pause: "Пауза", pause15: "15 минут", pause60: "1 час", pauseF: "До перезапуска", unpause: "Снять паузу",
    others: "Другие сервисы видят", running: "запущено", not_running: "не запущено", frozen: "заморожено", blocked: "закрыто", ok: "работает",
    own_rules: "Свои правила", shared_rules: "Общие правила", rule_hint: "Где можно работать именно этому приложению. Пусто - значит общие правила со страницы «Разрешено».",
    remove_rule: "Вернуть общие правила", custom: "Свои приложения", add_custom: "Добавить", custom_name: "Название", custom_match: "Имя файла или часть пути, через запятую",
    remove: "Удалить", ips: "IP и подсети", countries: "Страны", add: "Добавить", ip_ph: "64.137.54.87 или 64.137.54.0/24",
    country_ph: "Начните вводить страну", no_ips: "Нет разрешённых IP", no_countries: "Нет разрешённых стран",
    current_net: "Текущая сеть", router: "Роутер", net_name: "Название, например «Дом»", no_trusted: "Доверенных сетей пока нет",
    here: "вы здесь", rename: "Переименовать",
    s_saves: "раз VPN вернулся вовремя", s_freezes: "заморозок", s_blocks: "раз закрыл приложения", s_time: "в заморозке всего",
    legend_saves: "вернулся вовремя", legend_blocks: "закрыто", legend_other: "заморожено", trusted_list: "Доверенные сети", session: "С запуска Karnize",
    g_protect: "Защита", g_iface: "Интерфейс", g_system: "Система", g_files: "Файлы и помощь",
    o_freeze: "Замораживать при смене сети", o_freeze_d: "До завершения сетевой проверки",
    o_offline: "Замораживать при отказе IP-проверки", o_offline_d: "Если IP-сервисы не ответили и маршрут не подтверждён",
    o_ipv6: "Проверять IPv6", o_ipv6_d: "Ловит VPN, которые заворачивают только IPv4",
    o_dns: "Утечка DNS", o_dns_d: "Запросы к сайтам идут мимо VPN", dns_warn: "Предупреждать", dns_block: "Замораживать", dns_off: "Не проверять",
    o_grace: "Ждать разрешённый IP", o_grace_d: "Потом приложения закрываются", o_close: "Ждать закрытия", o_close_d: "Потом закрыть принудительно",
    o_interval: "Сверять IP раз в", o_interval_d: "Когда всё в порядке", o_agree: "Сервисов должны совпасть", o_agree_d: "Чтобы поверить IP",
    o_menubar: "Рядом со значком", mb_ip: "Страна и IP", mb_country: "Только страна", mb_icon: "Ничего",
    o_lang: "Язык", lang_auto: "Как в системе", o_notify: "Уведомления",
    o_autostart: "Запускать при входе в систему", o_update: "Проверять обновления", o_update_d: "Раз в сутки, ставятся только по клику",
    open_config: "Открыть config.yaml", open_log: "Открыть журнал", report: "Сообщить о проблеме", sec: "с",
    update_avail: "Доступна версия", update_btn: "Обновить", saved: "Сохранено", about_text: "Kill switch для приложений: замораживает выбранные программы, когда отваливается VPN или меняется IP. Открытый код, без телеметрии.",
    github: "Karnize на GitHub", license: "Лицензия GPL-3.0", telegram: "Сообщить об ошибке",
    history_empty: "Пока ничего не случилось", paused_until: "Пауза до", paused_forever: "Пауза до перезапуска",
  },
  en: {
    regional: "Regional environment",
    last_minute: "Last minute", traffic: "Traffic analysis", lead_traffic: "Physical Windows network adapters · sampled every 2 seconds", rx: "Download", tx: "Upload", total_rx: "Total received", total_tx: "Total sent", traffic_wait: "Waiting for adapter data", auto_update: "Install GitHub releases automatically", auto_update_hint: "With update checks enabled, Karnize installs the new release and restarts.",
    overview: "Overview", apps: "Apps", allow: "Allowed", networks: "Networks", stats: "Statistics",
    happ_routing: "Happ routing", lead_happ_routing: "Profile to import into Happ Desktop. Enter one domain per line. A mask such as *.example.com covers subdomains only. Unmatched addresses use the proxy.",
    router_active: "System routing is active · experimental mode", router_starting: "The routing service is starting", router_stopping: "The routing service is stopping", router_stopped: "The service is stopped. Filters may still be active", router_setup: "Use scripts/system-router.ps1 as administrator to configure system routing.",
    happ_ru_preset: "Add Russian domain zones",
    happ_via: "Through proxy", happ_direct: "Direct", happ_block: "Block", happ_generate: "Create import link", happ_link: "Happ import link",
    happ_start: "Connect Happ when Karnize starts", happ_start_hint: "Opens the saved Happ connection. Enable Karnize at login below to run it when you sign in.",
    vpn_name: "Windows VPN profile name", vpn_scope: "All-users profile", vpn_start: "Connect when Karnize starts", vpn_poll: "Check interval (5–600 seconds)", vpn_connected: "Connected", vpn_disconnected: "Disconnected", vpn_connecting: "Connecting", vpn_disconnecting: "Disconnecting", vpn_missing: "Profile not found", vpn_unknown: "Status unavailable", vpn_pending: "Waiting for check", vpn_failed: "Connection attempt failed",
    happ_proxy: "Happ proxy", happ_disabled: "Monitoring is off", happ_checking: "Waiting for first check",
    happ_reachable: "Proxy responding", happ_unavailable: "No response through proxy",
    happ_help: "Enter the local SOCKS5 or HTTP address from Happ Desktop. Clear the field to turn monitoring off.",
    history: "Events", routes: "Observed routes", no_routes: "No responses from service probes", route_check: "Check routes to services", credits: "Attribution", settings: "Settings", about: "About",
    lead_overview: "Your network and protected apps right now",
    lead_apps: "Karnize freezes the chosen apps when the network or IP isn't right. Each one can have its own rules.",
    lead_allow: "Where apps may run. Matching any one entry is enough.",
    lead_networks: "On trusted networks (home, office) apps run without the IP check. A network is recognised by its router.",
    lead_stats: "How often Karnize stepped in over the last 14 days",
    lead_history: "Recent events",
    lead_settings: "Changes are saved right away",
    ip: "Public IP", ipv6: "IPv6", dns: "DNS", network: "Network", none: "none", offline: "IP services did not respond", checking: "checking…",
    ipv6_none: "No IPv6, or it's off", dns_ok: "same country as the IP", dns_leak: "DNS and exit IP countries differ",
    h_ok: "Protection is on", h_frozen: "Apps are frozen", h_blocked: "Apps are closed", h_starting: "Checking IP…", close_in: "closing in",
    no_apps: "No protected apps are running", dns_unknown: "couldn't tell",
    trusted_net: "Trusted network", usual_net: "Regular network", unknown_net: "Router not visible",
    trust: "Trust this network", allow_ip: "Allow this IP", allow_country: "Allow country", check: "Check",
    pause: "Pause", pause15: "15 minutes", pause60: "1 hour", pauseF: "Until restart", unpause: "Resume",
    others: "Other services see", running: "running", not_running: "not running", frozen: "frozen", blocked: "closed", ok: "running",
    own_rules: "Own rules", shared_rules: "Shared rules", rule_hint: "Where this app may run. Empty means the shared rules from the Allowed page.",
    remove_rule: "Use shared rules", custom: "Your apps", add_custom: "Add", custom_name: "Name", custom_match: "File name or part of the path, comma-separated",
    remove: "Remove", ips: "IPs and subnets", countries: "Countries", add: "Add", ip_ph: "64.137.54.87 or 64.137.54.0/24",
    country_ph: "Start typing a country", no_ips: "No allowed IPs", no_countries: "No allowed countries",
    current_net: "Current network", router: "Router", net_name: "Name, e.g. \"Home\"", no_trusted: "No trusted networks yet",
    here: "you're here", rename: "Rename",
    s_saves: "times the VPN came back in time", s_freezes: "freezes", s_blocks: "times apps were closed", s_time: "spent frozen",
    legend_saves: "back in time", legend_blocks: "closed", legend_other: "frozen", trusted_list: "Trusted networks", session: "Since Karnize started",
    g_protect: "Protection", g_iface: "Interface", g_system: "System", g_files: "Files and help",
    o_freeze: "Freeze on network change", o_freeze_d: "Until the network checks finish",
    o_offline: "Freeze when the IP check fails", o_offline_d: "When the internet is gone entirely",
    o_ipv6: "Check IPv6", o_ipv6_d: "Catches VPNs that tunnel IPv4 only",
    o_dns: "DNS leaks", o_dns_d: "Lookups bypass the VPN", dns_warn: "Warn", dns_block: "Freeze", dns_off: "Don't check",
    o_grace: "Wait for an allowed IP", o_grace_d: "Then the apps are closed", o_close: "Wait for apps to quit", o_close_d: "Then force them",
    o_interval: "Check the IP every", o_interval_d: "While all is well", o_agree: "Services must agree", o_agree_d: "To trust an IP",
    o_menubar: "Next to the icon", mb_ip: "Country and IP", mb_country: "Country only", mb_icon: "Nothing",
    o_lang: "Language", lang_auto: "System", o_notify: "Notifications",
    o_autostart: "Start at login", o_update: "Check for updates", o_update_d: "Once a day, installed only when you click",
    open_config: "Open config.yaml", open_log: "Open log", report: "Report a problem", sec: "s",
    update_avail: "Version available:", update_btn: "Update", saved: "Saved", about_text: "A kill switch for apps: freezes the apps you choose when the VPN drops or your IP changes. Open source, no telemetry.",
    github: "Karnize on GitHub", license: "GPL-3.0 license", telegram: "Report a bug",
    history_empty: "Nothing has happened yet", paused_until: "Paused until", paused_forever: "Paused until restart",
  },
};

const ICONS = {
  regional: '<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/>',
  traffic: '<path d="M7 3v16m-4-4 4 4 4-4m6 6V5m-4 4 4-4 4 4"/>',
  overview: '<path d="M3 12h4l3-8 4 16 3-8h4"/>',
  apps: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
  allow: '<path d="M12 3l8 3v6c0 4.5-3.4 8-8 9-4.6-1-8-4.5-8-9V6z"/><path d="M8.5 12l2.5 2.5 4.5-5"/>',
  networks: '<path d="M2 9a15 15 0 0120 0"/><path d="M5.5 12.5a10 10 0 0113 0"/><path d="M9 16a5 5 0 016 0"/><circle cx="12" cy="19.5" r="1"/>',
  stats: '<path d="M4 20V10M10 20V4M16 20v-7M22 20H2"/>',
  history: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 00.3 1.8l.1.1a2 2 0 11-2.8 2.8l-.1-.1a1.7 1.7 0 00-1.8-.3 1.7 1.7 0 00-1 1.5V21a2 2 0 11-4 0v-.1a1.7 1.7 0 00-1.1-1.5 1.7 1.7 0 00-1.8.3l-.1.1a2 2 0 11-2.8-2.8l.1-.1a1.7 1.7 0 00.3-1.8 1.7 1.7 0 00-1.5-1H3a2 2 0 110-4h.1a1.7 1.7 0 001.5-1.1 1.7 1.7 0 00-.3-1.8l-.1-.1a2 2 0 112.8-2.8l.1.1a1.7 1.7 0 001.8.3H9a1.7 1.7 0 001-1.5V3a2 2 0 114 0v.1a1.7 1.7 0 001 1.5 1.7 1.7 0 001.8-.3l.1-.1a2 2 0 112.8 2.8l-.1.1a1.7 1.7 0 00-.3 1.8V9a1.7 1.7 0 001.5 1H21a2 2 0 110 4h-.1a1.7 1.7 0 00-1.5 1z"/>',
  happ_routing: '<path d="M5 6h14m-7 0v12m-5-5 5 5 5-5"/>',
  about: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5v.5"/>',
  check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
  snow: '<path d="M12 2v20M4.9 7l14.2 10M4.9 17L19.1 7"/>',
  stop: '<path d="M6 6l12 12M18 6L6 18"/>',
  pause: '<path d="M9 5v14M15 5v14"/>',
};
const svg = (name) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${ICONS[name]}</svg>`;
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

const PAGES = ["overview", "traffic", "apps", "allow", "happ_routing", "regional", "networks", "stats", "history", "settings", "about"];
let S = null; // last state
let page = (location.hash || "#overview").slice(1);
let countries = [];
let openRule = null; // app id whose rule editor is open
let lastJSON = "";
const t = (k) => (L[S?.lang] || L.ru)[k] || L.en[k] || k;

async function api(op, data = {}) {
  const r = await fetch("/api/do", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ op, ...data }) });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) {
    toast(j.error || r.statusText);
    return false;
  }
  await refresh(true);
  return true;
}

let toastTimer;
function toast(msg) {
  const el = document.getElementById("toast");
  el.textContent = msg;
  el.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => (el.hidden = true), 3500);
}

function country(c) {
  if (!c) return "";
  return S.goos === "windows" ? `${esc(c.name)} (${esc(c.code)})` : `${esc(c.flag)} ${esc(c.name)}`;
}

function fmtDur(sec) {
  sec = Math.round(sec || 0);
  const en = S.lang === "en";
  if (sec < 60) return `${sec} ${t("sec")}`;
  const m = Math.floor(sec / 60), h = Math.floor(m / 60);
  if (!h) return `${m} ${en ? "min" : "мин"}`;
  return `${h} ${en ? "h" : "ч"} ${m % 60} ${en ? "min" : "мин"}`;
}

// ---------- pages ----------

function heroActions() {
  if (S.routerStatus === "active") return `<button class="btn" data-op="check_now">${t("check")}</button>`;
  const a = [];
  if (S.paused) return `<button class="btn primary" data-op="unpause">${t("unpause")}</button>`;
  if (S.ip && !S.allowedNow && (S.reason === "ip" || S.reason === "v6")) {
    a.push(`<button class="btn primary" data-op="allow_current_ip">${t("allow_ip")}</button>`);
    if (S.country) a.push(`<button class="btn" data-op="allow_current_country">${t("allow_country")}: ${country(S.country)}</button>`);
  }
  a.push(`<button class="btn" data-op="check_now">${t("check")}</button>`);
  a.push(`<select class="btn" id="pauseSel"><option value="">${t("pause")}…</option><option value="15">${t("pause15")}</option><option value="60">${t("pause60")}</option><option value="0">${t("pauseF")}</option></select>`);
  return a.join("");
}

function heroTitle() {
  if (["active", "starting", "stopping", "stopped"].includes(S.routerStatus)) return t("router_" + S.routerStatus);
  if (S.paused) return S.pausedUntil === "forever" ? t("paused_forever") : `${t("paused_until")} ${esc(S.pausedUntil)}`;
  return t("h_" + S.status);
}

// The reason and countdown, then every running app with its own state:
// apps with their own rules can be fine while the rest are frozen.
function heroSub() {
  const lines = [];
  if (!S.paused && (S.status === "frozen" || S.status === "blocked") && S.reasonText) {
    lines.push(esc(S.reasonText) + (S.status === "frozen" && S.reason !== "net" ? ` · ${t("close_in")} ${S.graceLeft} ${t("sec")}` : ""));
  }
  const protectedApps = S.apps.filter((a) => a.enabled && (a.running || a.status === "blocked"));
  if (!protectedApps.length) lines.push(t("no_apps"));
  else lines.push(protectedApps.map((a) => {
    const status = a.status === "frozen" ? t("frozen") : a.status === "blocked" ? t("blocked") : t("ok");
    return `${esc(a.name)} · ${status}${a.reason ? ` (${esc(a.reason)})` : ""}`;
  }).join("<br>"));
  return lines.join("<br>");
}

function happTile() {
  const ips = S.happ?.ips || [];
  const status = !S.settings.happ_proxy ? "happ_disabled" : !S.happ?.checked ? "happ_checking"
    : ips.length ? "happ_reachable" : "happ_unavailable";
  return `<div class="card tile"><div class="k">${t("happ_proxy")}</div>
    <div class="v">${t(status)}</div><div class="s selectable">${ips.map(esc).join(", ")}</div></div>`;
}

function trafficBytes(n) {
  const units = ["B","KiB","MiB","GiB","TiB"];
  const i = Math.min(units.length-1, Math.max(0, Math.floor(Math.log2(n || 1)/10)));
  return (n/1024**i).toLocaleString(undefined,{maximumFractionDigits:1})+" "+units[i];
}
function trafficTile() {
  const v=S.traffic;
  return `<div class="card tile"><a class="k" href="#traffic">${t("traffic")}</a><div class="v">${v?.Ready ? "↓ "+trafficBytes(v.Rx)+"/s" : t("traffic_wait")}</div>${v?.Ready ? `<div class="s">↑ ${trafficBytes(v.Tx)}/s</div>` : ""}</div>`;
}
function traffic() {
  if (!S.traffic?.Ready) return `<div class="card pad">${t("traffic_wait")}</div>`;
  const adapters = S.traffic.Interfaces.map(n=>`<section><h2>${esc(n.Name)}</h2><div class="card pad"><p>↓ ${t("rx")} · ${trafficBytes(n.Rx)}/s</p><p>↑ ${t("tx")} · ${trafficBytes(n.Tx)}/s</p><p>${t("total_rx")} · ${trafficBytes(n.Received)}</p><p>${t("total_tx")} · ${trafficBytes(n.Sent)}</p></div></section>`).join("");
  const rows = [...(S.traffic.History || [])].reverse().map(p => `<tr><td>${new Date(p.At*1000).toLocaleTimeString()}</td><td>${trafficBytes(p.Rx)}/s</td><td>${trafficBytes(p.Tx)}/s</td></tr>`).join("");
  return adapters + `<h2>${t("last_minute")}</h2><div class="card pad"><table style="width:100%;text-align:left"><thead><tr><th></th><th>↓ ${t("rx")}</th><th>↑ ${t("tx")}</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}

function overview() {
  const icon = { ok: "check", frozen: "snow", starting: "snow", blocked: "stop", paused: "pause" }[S.status];
  const grace = S.settings.grace || 1;
  const bar = S.status === "frozen" && S.reason !== "net" ? `<div class="bar" style="width:${Math.max(0, (S.graceLeft / grace) * 100)}%"></div>` : "";
  const upd = S.update ? `<div class="banner"><b>${t("update_avail")} ${esc(S.update)}</b><span class="grow"></span><button class="btn primary" data-op="install_update">${t("update_btn")}</button></div>` : "";
  const ipV = S.offline ? t("offline") : S.ip ? esc(S.ip) : t("checking");
  const others = S.others && S.others.length ? `<div class="s">${t("others")}: ${S.others.map(esc).join(", ")}</div>` : "";
  const sources = S.others?.length ? Object.entries(S.ipServiceResults || {}).map(([service, ip]) => {
    const host = new URL(service).hostname;
    return `<div class="s selectable">${esc(host)} → ${esc(ip)}</div>`;
  }).join("") : "";
  const dnsTile = S.dns
    ? `<div class="card tile ${S.dnsLeak ? "warn" : ""}"><div class="k">${t("dns")}</div><div class="v">${esc(S.dns)}</div><div class="s">${country(S.dnsCountry)}${S.country?.code && S.dnsCountry?.code ? " · " + t(S.country.code === S.dnsCountry.code ? "dns_ok" : "dns_leak") : ""}</div></div>`
    : `<div class="card tile"><div class="k">${t("dns")}</div><div class="v">-</div><div class="s">${t("dns_unknown")}</div></div>`;
  const netTile = S.network
    ? `<div class="card tile"><div class="k">${t("network")}</div><div class="v">${esc(S.network)}</div><div class="s">${t("trusted_net")}</div></div>`
    : `<div class="card tile"><div class="k">${t("network")}</div><div class="v">${S.netId ? t("usual_net") : t("unknown_net")}</div>${S.netId ? `<div class="s selectable">${t("router")} ${esc(S.netId)}</div><div class="row"><button class="btn small" data-go="networks">${t("trust")}…</button></div>` : ""}</div>`;
  const routes = S.routes?.length
    ? S.routes.map((r) => `<span class="badge selectable">${esc(r.IP)} ${esc(r.Country)}</span>`).join(" ")
    : t("no_routes");
  return `${upd}
  <div class="card hero ${S.status}">
    <div class="orb">${svg(icon)}</div>
    <div class="hero-text"><div class="title">${heroTitle()}</div><div class="sub">${heroSub()}</div></div>
    <div class="actions">${heroActions()}</div>${bar}
  </div>
  <div class="grid">
    <div class="card tile"><div class="k">${t("ip")}</div><div class="v selectable">${ipV}</div><div class="s">${country(S.country)}</div>${others}${sources}</div>
    <div class="card tile ${S.reason === "v6" ? "warn" : ""}"><div class="k">${t("ipv6")}</div><div class="v selectable">${S.ip6 ? esc(S.ip6) : "-"}</div><div class="s">${S.ip6 ? country(S.country6) : t("ipv6_none")}</div></div>
    ${dnsTile}
    ${netTile}
    ${S.goos==="windows" ? trafficTile() : ""}
    ${happTile()}
    ${S.goos === "windows" && S.settings.windows_vpn_profile ? `<div class="card tile"><div class="k">Windows VPN</div><div class="v">${t("vpn_" + (S.settings.windows_vpn_status || "pending"))}</div><div class="s selectable">${esc(S.settings.windows_vpn_profile)}</div></div>` : ""}
  </div>
  <div class="overview-details">
    <section><h2>${t("routes")}</h2><div class="card pad">${routes}</div></section>
    <section><h2>${t("history")}</h2>${history(5)}</section>
  </div>`;
}

function ruleEditor(app) {
  const r = app.rule || { ips: [], countries: [] };
  return `<div class="rule">
    <div class="hint">${t("rule_hint")}</div>
    ${allowEditor(r, app.id)}
    ${app.rule ? `<button class="btn small" style="margin-top:12px" data-op="remove_rule" data-app="${esc(app.id)}">${t("remove_rule")}</button>` : ""}
  </div>`;
}

// A steady colour per app name, so the list is easy to scan.
function avatarStyle(name) {
  let h = 0;
  for (const ch of name) h = (h * 31 + ch.charCodeAt(0)) % 360;
  return `background:hsl(${h} 60% 50% / .16);color:hsl(${h} 55% 45%)`;
}

function appRow(a) {
  const st = !a.running ? `<span class="badge">${t("not_running")}</span>`
    : `<span class="badge ${esc(a.status)}">${a.status === "frozen" ? t("frozen") : a.status === "blocked" ? t("blocked") : t("running")}</span>`;
  const rules = a.enabled
    ? `<button class="btn small" data-rule="${esc(a.id)}">${a.rule ? t("own_rules") : t("shared_rules")} ▾</button>` : "";
  const toggle = a.custom
    ? `<button class="btn small danger" data-op="remove_custom" data-app="${esc(a.id)}">${t("remove")}</button>`
    : `<label class="switch"><input type="checkbox" data-toggle="${esc(a.id)}" ${a.enabled ? "checked" : ""}><span></span></label>`;
  const reason = a.reason ? ` <span class="muted">${esc(a.reason)}</span>` : "";
  const meta = a.enabled ? st + reason : "";
  const match = a.custom ? esc((a.match || []).join(", ")) : "";
  return `<div class="item"><div class="avatar" style="${avatarStyle(a.name)}">${esc(a.name[0])}</div>
    <div class="app-identity"><div class="name">${esc(a.name)}</div><div class="meta">${match} ${meta}</div></div>
    <div class="end">${a.custom ? st : ""}${rules}${toggle}</div></div>
    ${openRule === a.id && a.enabled ? ruleEditor(a) : ""}`;
}

function apps() {
  const pre = S.apps.filter((a) => !a.custom), cus = S.apps.filter((a) => a.custom);
  pre.sort((a, b) => (b.enabled - a.enabled) || a.name.localeCompare(b.name));
  return `<div class="card list">${pre.map(appRow).join("")}</div>
  <h2>${t("custom")}</h2>
  <div class="card list">${cus.map(appRow).join("")}
    <div class="item"><div class="add custom-app-form">
      <input id="cName" aria-label="${t("custom_name")}" placeholder="${t("custom_name")}">
      <input id="cMatch" aria-label="${t("custom_match")}" placeholder="${t("custom_match")}">
      <button class="btn" id="cAdd">${t("add_custom")}</button></div></div>
  </div>`;
}

function allowEditor(r, app = "") {
  const ips = r.ips.length ? r.ips.map((ip) => `<span class="chip selectable">${esc(ip)}<button title="${t("remove")}" data-op="remove_ip" data-app="${esc(app)}" data-value="${esc(ip)}">×</button></span>`).join("") : `<div class="empty">${t("no_ips")}</div>`;
  const cs = r.countries.length ? r.countries.map((c) => `<span class="chip">${country(c)}<button title="${t("remove")}" data-op="remove_country" data-app="${esc(app)}" data-value="${esc(c.code)}">×</button></span>`).join("") : `<div class="empty">${t("no_countries")}</div>`;
  const opts = countries.map((c) => `<option value="${esc(c.name)} (${esc(c.code)})">`).join("");
  return `<div class="k" style="margin-top:6px">${t("countries")}</div><div class="chips">${cs}</div>
    <div class="add"><input list="cl-${esc(app)}" data-addc="${esc(app)}" placeholder="${t("country_ph")}"><datalist id="cl-${esc(app)}">${opts}</datalist><button class="btn" data-addcbtn="${esc(app)}">${t("add")}</button></div>
    <div class="k" style="margin-top:14px">${t("ips")}</div><div class="chips">${ips}</div>
    <div class="add"><input data-addip="${esc(app)}" placeholder="${t("ip_ph")}"><button class="btn" data-addipbtn="${esc(app)}">${t("add")}</button></div>`;
}

function allow() {
  return `<div class="card pad">${allowEditor(S.allow)}</div>`;
}

function networks() {
  const list = (S.trusted || []).map((n) => `<div class="item"><div class="avatar">${svg("networks")}</div>
    <div><div class="name">${esc(n.name)} ${n.current ? `<span class="badge ok">${t("here")}</span>` : ""}</div><div class="meta selectable">${t("router")} ${esc(n.id)}</div></div>
    <div class="end"><button class="btn small" data-rename="${esc(n.id)}" data-name="${esc(n.name)}">${t("rename")}</button><button class="btn small danger" data-op="untrust_network" data-value="${esc(n.id)}">${t("remove")}</button></div></div>`).join("");
  const cur = S.network ? "" : `<h2>${t("current_net")}</h2><div class="card pad">${S.netId
    ? `<div class="meta selectable">${t("router")} ${esc(S.netId)}</div><div class="add"><input id="netName" placeholder="${t("net_name")}"><button class="btn primary" id="trustBtn">${t("trust")}</button></div>`
    : `<div class="empty">${t("unknown_net")}</div>`}</div>`;
  return `${cur}<h2>${t("trusted_list")}</h2><div class="card list">${list || `<div class="item"><div class="empty">${t("no_trusted")}</div></div>`}</div>`;
}

function statsNumbers() {
  const tot = S.stats.days.reduce((a, d) => ({ saves: a.saves + d.saves, freezes: a.freezes + d.freezes, blocks: a.blocks + d.blocks, sec: a.sec + d.frozen_seconds }), { saves: 0, freezes: 0, blocks: 0, sec: 0 });
  return `<div class="stats">
    <div class="card stat"><div class="n">${tot.saves}</div><div class="l">${t("s_saves")}</div></div>
    <div class="card stat"><div class="n">${tot.freezes}</div><div class="l">${t("s_freezes")}</div></div>
    <div class="card stat"><div class="n">${tot.blocks}</div><div class="l">${t("s_blocks")}</div></div>
    <div class="card stat"><div class="n">${fmtDur(tot.sec)}</div><div class="l">${t("s_time")}</div></div>
  </div>`;
}

function chart() {
  const days = S.stats.days;
  const max = Math.max(1, ...days.map((d) => d.saves + d.blocks + Math.max(0, d.freezes - d.saves - d.blocks)));
  const W = 700, H = 150, bw = W / days.length;
  const bars = days.map((d, i) => {
    const x = i * bw + bw * 0.2, w = bw * 0.6;
    const other = Math.max(0, d.freezes - d.saves - d.blocks);
    const hs = (d.saves / max) * (H - 24), hb = (d.blocks / max) * (H - 24), ho = (other / max) * (H - 24);
    let y = H - 20;
    const seg = (h, c) => { if (h <= 0) return ""; y -= h; return `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="3" fill="${c}"/>`; };
    const label = d.date.slice(8) + "." + d.date.slice(5, 7);
    return seg(hs, "var(--ok)") + seg(hb, "var(--bad)") + seg(ho, "var(--warn)") +
      `<text x="${x + w / 2}" y="${H - 4}" text-anchor="middle" font-size="10" fill="var(--muted)">${label}</text>`;
  }).join("");
  return `<div class="card chart"><svg viewBox="0 0 ${W} ${H}" preserveAspectRatio="none">${bars}<line x1="0" x2="${W}" y1="${H - 20}" y2="${H - 20}" stroke="var(--line)"/></svg>
    <div class="legend"><span><i style="background:var(--ok)"></i>${t("legend_saves")}</span><span><i style="background:var(--bad)"></i>${t("legend_blocks")}</span><span><i style="background:var(--warn)"></i>${t("legend_other")}</span></div></div>`;
}

function stats() {
  const s = S.stats.session;
  return `${statsNumbers()}<h2>14 ${S.lang === "en" ? "days" : "дней"}</h2>${chart()}
    <h2>${t("session")}</h2><div class="card pad">${t("s_freezes")}: <b>${s.Freezes}</b> · ${t("legend_saves")}: <b>${s.Saves}</b> · ${t("legend_blocks")}: <b>${s.Blocks}</b> · ${t("s_time")}: <b>${fmtDur(s.FrozenSeconds)}</b></div>`;
}

function history(limit = S.history?.length) {
  if (!S.history || !S.history.length) return `<div class="card pad empty">${t("history_empty")}</div>`;
  return `<div class="card list hist">${S.history.slice(0, limit).map((h) => `<div class="item"><span class="dot ${esc(h.kind)}"></span><span class="time">${esc(h.date)} ${esc(h.time)}</span><span class="selectable">${esc(h.text)}</span></div>`).join("")}</div>`;
}

function toggleSet(key, title, desc, value) {
  return `<div class="set"><div class="txt"><b>${title}</b>${desc ? `<span>${desc}</span>` : ""}</div><label class="switch"><input type="checkbox" aria-label="${esc(title)}" data-set="${key}" ${value ? "checked" : ""}><span></span></label></div>`;
}
function numSet(key, title, desc, value, unit = t("sec")) {
  return `<div class="set"><div class="txt"><b>${title}</b><span>${desc}</span></div><div class="field"><input type="number" min="0" data-num="${key}" value="${value}"> ${unit}</div></div>`;
}
function selSet(key, title, desc, value, opts) {
  return `<div class="set"><div class="txt"><b>${title}</b>${desc ? `<span>${desc}</span>` : ""}</div><div class="field"><select data-sel="${key}">${opts.map(([v, l]) => `<option value="${v}" ${v === value ? "selected" : ""}>${l}</option>`).join("")}</select></div></div>`;
}

function settings() {
  const s = S.settings;
  return `<h2>${t("g_protect")}</h2><div class="card">
    ${toggleSet("freeze_on_network_change", t("o_freeze"), t("o_freeze_d"), s.freeze_on_network_change)}
    ${toggleSet("block_when_offline", t("o_offline"), t("o_offline_d"), s.block_when_offline)}
    ${toggleSet("route_check", t("route_check"), "", s.route_check)}
    ${toggleSet("check_ipv6", t("o_ipv6"), t("o_ipv6_d"), s.check_ipv6)}
    ${selSet("dns_check", t("o_dns"), t("o_dns_d"), s.dns_check, [["warn", t("dns_warn")], ["block", t("dns_block")], ["off", t("dns_off")]])}
    ${numSet("grace", t("o_grace"), t("o_grace_d"), s.grace)}
    ${numSet("close_timeout", t("o_close"), t("o_close_d"), s.close_timeout)}
    ${numSet("check_interval", t("o_interval"), t("o_interval_d"), s.check_interval)}
    ${numSet("min_agree", t("o_agree"), t("o_agree_d"), s.min_agree, "")}
  </div>
  ${S.goos === "windows" ? `<h2>Windows VPN</h2><div class="card">
   <div class="set"><div class="txt"><label for="vpnProfile">${t("vpn_name")}</label><span>${s.windows_vpn_profile ? t("vpn_"+(s.windows_vpn_status || "pending")) : ""}</span></div><input id="vpnProfile" placeholder="VPN Sudent" value="${esc(s.windows_vpn_profile || "")}"></div>
   ${toggleSet("windows_vpn_all_users",t("vpn_scope"),"",s.windows_vpn_all_users)}
   ${toggleSet("windows_vpn_start",t("vpn_start"),"",s.windows_vpn_start)}
   ${numSet("windows_vpn_poll",t("vpn_poll"),"",s.windows_vpn_poll)}</div>` : ""}
  <h2>${t("happ_proxy")}</h2>
  <div class="card">
    ${S.goos === "windows" ? toggleSet("happ_connect_on_start", t("happ_start"), t("happ_start_hint"), s.happ_connect_on_start) : ""}
    <div class="set">
      <div class="txt"><label for="happProxy">${t("happ_proxy")}</label><span id="happHelp">${t("happ_help")}</span></div>
      <input id="happProxy" aria-describedby="happHelp" type="text" spellcheck="false"
        placeholder="socks5://127.0.0.1:10808" value="${esc(s.happ_proxy || "")}">
    </div>
  </div>
  ${S.goos === "windows" ? `<div class="card pad">${t("router_setup")}</div>` : ""}
  <h2>${t("g_iface")}</h2><div class="card">
    ${selSet("menubar", t("o_menubar"), "", s.menubar, [["ip", t("mb_ip")], ["country", t("mb_country")], ["icon", t("mb_icon")]])}
    ${selSet("language", t("o_lang"), "", s.language, [["auto", t("lang_auto")], ["ru", "Русский"], ["en", "English"]])}
    ${toggleSet("notifications", t("o_notify"), "", s.notifications)}
  </div>
  <h2>${t("g_system")}</h2><div class="card">
    <div class="set"><div class="txt"><b>${t("o_autostart")}</b></div><label class="switch"><input type="checkbox" id="autostart" ${S.autostart ? "checked" : ""}><span></span></label></div>
    ${toggleSet("auto_update", t("auto_update"), t("auto_update_hint"), s.auto_update)}
    ${toggleSet("update_check", t("o_update"), t("o_update_d"), s.update_check)}
  </div>
  <h2>${t("g_files")}</h2><div class="card pad" style="display:flex;gap:8px;flex-wrap:wrap">
    <button class="btn" data-op="open_config">${t("open_config")}</button>
    <button class="btn" data-op="open_log">${t("open_log")}</button>
    <button class="btn" data-op="report">${t("report")}</button>
  </div>`;
}

function about() {
  return `<div class="card about"><img src="icon.png" alt=""><div class="big">Karnize ${esc(S.version)}</div>
    <p>${t("about_text")}</p>
    <div class="links"><button class="btn" data-url="https://github.com/CriptoRochy/Karnize">${t("github")}</button><button class="btn" data-url="https://github.com/CriptoRochy/Karnize/issues">${t("telegram")}</button><button class="btn primary" data-url="https://github.com/CriptoRochy/Karnize/blob/main/NOTICE">${t("credits")}</button></div>
    <p style="font-size:12px">Karnize · ${t("license")}</p></div>`;
}

const happDraft = { proxy: "", direct: "", block: "", link: "" };
const happFields = [["proxy", "happ_via"], ["direct", "happ_direct"], ["block", "happ_block"]];

function happ_routing() {
  const editors = happFields.map(([key, title]) =>
    `<label class="happ-field">${t(title)}<textarea data-happ-rule="${key}" rows="5" spellcheck="false">${esc(happDraft[key])}</textarea></label>`
  ).join("");
  return `<form id="happRules" class="card pad happ-profile">${editors}
    <button class="btn" type="button" id="happRuPreset">${t("happ_ru_preset")}</button>
    <button class="btn primary" type="submit">${t("happ_generate")}</button>
    <label class="happ-field" id="happOutput" ${happDraft.link ? "" : "hidden"}>${t("happ_link")}
      <input id="happLink" type="text" readonly value="${esc(happDraft.link)}">
    </label>
  </form>`;
}

document.addEventListener("click", (event) => {
  if (!event.target.closest("#happRuPreset")) return;
  const field = document.querySelector('[data-happ-rule="direct"]');
  const entries = field.value.split("\n").map((entry) => entry.trim()).filter(Boolean);
  field.value = [...new Set([...entries, ".ru", ".рф", ".su", ".ru.net"])].join("\n");
  field.dispatchEvent(new Event("input", { bubbles: true }));
});

document.addEventListener("input", (event) => {
  const key = event.target.dataset.happRule;
  if (!key) return;
  happDraft[key] = event.target.value;
  happDraft.link = "";
  document.getElementById("happOutput").hidden = true;
});

document.addEventListener("submit", async (event) => {
  if (event.target.id !== "happRules") return;
  event.preventDefault();
  const body = JSON.stringify({ proxy: happDraft.proxy, direct: happDraft.direct, block: happDraft.block });
  try {
    const response = await fetch("/api/happ-profile", {
      method: "POST", headers: { "Content-Type": "application/json" }, body,
    });
    const data = await response.json();
    if (!response.ok) return toast(data.error || response.statusText);
    if (JSON.stringify({ proxy: happDraft.proxy, direct: happDraft.direct, block: happDraft.block }) !== body) return;
    happDraft.link = data.link;
    if (page === "happ_routing") {
      const field = document.getElementById("happLink");
      field.value = happDraft.link;
      document.getElementById("happOutput").hidden = false;
      field.focus();
      field.select();
    }
  } catch (error) {
    toast(error.message);
  }
});

const RENDER = { overview, traffic, apps, allow, happ_routing, regional, networks, stats, history, settings, about };

function nav() {
  const bad = S.status === "frozen" || S.status === "blocked";
  document.getElementById("nav").innerHTML = PAGES.filter(p => !["traffic", "regional"].includes(p) || S.goos === "windows").map((p) =>
    `<a href="#${p}" class="${p === page ? "on" : ""}">${svg(p)}<span>${t(p)}</span>${p === "overview" && bad ? `<span class="badge ${S.status}">!</span>` : ""}</a>`).join("");
  document.getElementById("ver").textContent = S.version;
}

function render() {
  if (!PAGES.includes(page) || (page === "regional" && S.goos !== "windows")) page = "overview";
  document.documentElement.lang = S.lang;
  nav();
  const main = document.getElementById("main");
  const keep = main.scrollTop;
  main.innerHTML = `<div class="page"><h1>${t(page)}</h1><p class="lead">${t("lead_" + page) === "lead_" + page ? "" : t("lead_" + page)}</p>${RENDER[page]()}</div>`;
  main.scrollTop = keep;
  if (page === "regional") loadRegionalForm();
}

// Re-render on changes, but never under the user's fingers.
async function refresh(force = false) {
  try {
    const r = await fetch("/api/state");
    if (!r.ok) return;
    const txt = await r.text();
    if (!force && txt === lastJSON) return;
    if (page === "regional" && document.getElementById("regional-form")) {
      const previous = S;
      S = JSON.parse(txt);
      lastJSON = txt;
      if (previous.status !== S.status || previous.version !== S.version || previous.lang !== S.lang) nav();
      updateRegionalNetwork();
      return;
    }
    const a = document.activeElement;
    if (!force && a && a.closest("main") && (a.tagName === "INPUT" || a.tagName === "SELECT" || a.tagName === "TEXTAREA")) return;
    lastJSON = txt;
    S = JSON.parse(txt);
    render();
  } catch (_) { /* Karnize restarting: try again on the next tick */ }
}

// ---------- events ----------

function countryCode(v) {
  const m = /\(([A-Za-z]{2})\)\s*$/.exec(v.trim());
  if (m) return m[1].toUpperCase();
  const byName = countries.find((c) => c.name.toLowerCase() === v.trim().toLowerCase());
  return byName ? byName.code : v.trim().toUpperCase();
}

document.addEventListener("click", async (e) => {
  const el = e.target.closest("[data-op],[data-url],[data-go],[data-rule],[data-addcbtn],[data-addipbtn],[data-rename],#cAdd,#trustBtn");
  if (!el) return;
  e.preventDefault();
  if (el.dataset.url) return api("open_url", { value: el.dataset.url });
  if (el.dataset.go) { location.hash = el.dataset.go; return; }
  if (el.dataset.rule !== undefined) { openRule = openRule === el.dataset.rule ? null : el.dataset.rule; return render(); }
  if (el.dataset.addcbtn !== undefined) {
    const app = el.dataset.addcbtn, inp = document.querySelector(`[data-addc="${CSS.escape(app)}"]`);
    if (!inp.value.trim()) return;
    if (app && !S.apps.find((a) => a.id === app).rule) await api("set_rule", { app, countries: [countryCode(inp.value)] });
    else await api("add_country", { app, value: countryCode(inp.value) });
    return;
  }
  if (el.dataset.addipbtn !== undefined) {
    const app = el.dataset.addipbtn, inp = document.querySelector(`[data-addip="${CSS.escape(app)}"]`);
    if (!inp.value.trim()) return;
    if (app && !S.apps.find((a) => a.id === app).rule) await api("set_rule", { app, ips: [inp.value.trim()] });
    else await api("add_ip", { app, value: inp.value.trim() });
    return;
  }
  if (el.dataset.rename) {
    // Inline rename (WebKit windows have no prompt()).
    const row = el.closest(".item"), nameEl = row.querySelector(".name");
    nameEl.innerHTML = `<input class="rn" value="${esc(el.dataset.name)}" style="border:1px solid var(--line);border-radius:8px;padding:4px 8px">`;
    const inp = nameEl.querySelector("input");
    inp.focus();
    inp.select();
    const done = async () => { inp.onblur = null; if (inp.value.trim()) await api("rename_network", { app: el.dataset.rename, value: inp.value }); else render(); };
    inp.onblur = done;
    inp.onkeydown = (k) => { if (k.key === "Enter") inp.blur(); if (k.key === "Escape") { inp.onblur = null; render(); } };
    return;
  }
  if (el.id === "cAdd") {
    const name = document.getElementById("cName").value, match = document.getElementById("cMatch").value.split(",");
    if (await api("add_custom", { value: name, ips: match })) toast(t("saved"));
    return;
  }
  if (el.id === "trustBtn") return api("trust_network", { value: document.getElementById("netName").value });
  const d = el.dataset;
  if (d.op === "remove_rule" && openRule === d.app) openRule = null;
  await api(d.op, { app: d.app || "", value: d.value || "" });
});

document.addEventListener("change", async (e) => {
  const el = e.target;
  if (el.id === "pauseSel" && el.value !== "") return api("pause", { minutes: +el.value });
  if (el.dataset.toggle) return api("toggle_app", { app: el.dataset.toggle });
  if (el.id === "autostart") return api("autostart", { value: el.checked ? "on" : "off" });
  const set = (k, v) => api("settings", { settings: { [k]: v } }).then((ok) => ok && toast(t("saved")));
  if (el.id === "vpnProfile") return set("windows_vpn_profile", el.value);
  if (el.id === "happProxy") return set("happ_proxy", el.value);
  if (el.dataset.set) return set(el.dataset.set, el.checked);
  if (el.dataset.num) return set(el.dataset.num, +el.value);
  if (el.dataset.sel) return set(el.dataset.sel, el.value);
});

document.addEventListener("keydown", (e) => {
  if (e.key !== "Enter") return;
  const el = e.target;
  if (el.id === "happProxy") { el.blur(); return; }
  const btn = el.dataset.addc !== undefined ? document.querySelector(`[data-addcbtn="${CSS.escape(el.dataset.addc)}"]`)
    : el.dataset.addip !== undefined ? document.querySelector(`[data-addipbtn="${CSS.escape(el.dataset.addip)}"]`)
    : el.id === "netName" ? document.getElementById("trustBtn") : el.id === "cMatch" ? document.getElementById("cAdd") : null;
  if (btn) btn.click();
});

window.addEventListener("hashchange", () => { page = location.hash.slice(1); openRule = null; render(); });

(async () => {
  await refresh(true);
  countries = await fetch("/api/countries").then((r) => r.json()).catch(() => []);
  if (page === "allow" || page === "apps") render();
  setInterval(refresh, 1000);
})();
