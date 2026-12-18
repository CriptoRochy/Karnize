"use strict";

const regionPresets = {
  Canada: ["en-CA", "America/Vancouver", 49.2827, -123.1207],
  Germany: ["de-DE", "Europe/Berlin", 52.52, 13.405],
  Japan: ["ja-JP", "Asia/Tokyo", 35.6762, 139.6503],
  "United States": ["en-US", "America/New_York", 40.7128, -74.006],
  "United States — Los Angeles": ["en-US", "America/Los_Angeles", 34.0522, -118.2437],
  "Canada — Toronto": ["en-CA", "America/Toronto", 43.6532, -79.3832],
  "United Kingdom": ["en-GB", "Europe/London", 51.5072, -0.1276],
  France: ["fr-FR", "Europe/Paris", 48.8566, 2.3522],
  Netherlands: ["nl-NL", "Europe/Amsterdam", 52.3676, 4.9041],
  Italy: ["it-IT", "Europe/Rome", 41.9028, 12.4964],
  Spain: ["es-ES", "Europe/Madrid", 40.4168, -3.7038],
  Poland: ["pl-PL", "Europe/Warsaw", 52.2297, 21.0122],
  "South Korea": ["ko-KR", "Asia/Seoul", 37.5665, 126.978],
  "Australia — Sydney": ["en-AU", "Australia/Sydney", -33.8688, 151.2093],
  "Australia — Perth": ["en-AU", "Australia/Perth", -31.9505, 115.8605],
  Brazil: ["pt-BR", "America/Sao_Paulo", -23.5505, -46.6333],
  Mexico: ["es-MX", "America/Mexico_City", 19.4326, -99.1332],
  Turkey: ["tr-TR", "Europe/Istanbul", 41.0082, 28.9784],
  Kazakhstan: ["kk-KZ", "Asia/Almaty", 43.222, 76.8512],
  Ukraine: ["uk-UA", "Europe/Kyiv", 50.4501, 30.5234],
  Russia: ["ru-RU", "Europe/Moscow", 55.7558, 37.6173],
};

const regionalCities = [
  "Vancouver|Ванкувер|Канада", "Berlin|Берлин|Германия", "Tokyo|Токио|Япония",
  "New York|Нью-Йорк|США", "Los Angeles|Лос-Анджелес|США", "Toronto|Торонто|Канада",
  "London|Лондон|Великобритания", "Paris|Париж|Франция", "Amsterdam|Амстердам|Нидерланды",
  "Rome|Рим|Италия", "Madrid|Мадрид|Испания", "Warsaw|Варшава|Польша",
  "Seoul|Сеул|Южная Корея", "Sydney|Сидней|Австралия", "Perth|Перт|Австралия",
  "São Paulo|Сан-Паулу|Бразилия", "Mexico City|Мехико|Мексика", "Istanbul|Стамбул|Турция",
  "Almaty|Алматы|Казахстан", "Kyiv|Киев|Украина", "Moscow|Москва|Россия",
];
const regionalPlaces = Object.keys(regionPresets).map((preset, i) => ({
  preset, aliases: regionalCities[i].split("|"),
}));
const regionalDrafts = new Map();

function regional() {
  const local = (ru, en) => S.lang === "en" ? en : ru;
  return `<section id="regional-form" class="regional-form">
    <div id="regional-network">
      <div data-regional-observation></div>
      <p data-regional-web-network role="status" hidden></p>
      <button class="btn" type="button" data-op="check_happ_now">${t("check")}</button>
      <a href="#settings">${t("happ_proxy")}</a>
      <button type="button" id="regional-open-setup">${local("Настроить подключения", "Set up connections")}</button>
      <dialog id="regional-setup" class="regional-dialog regional-setup" aria-labelledby="regional-setup-title">
        <h2 id="regional-setup-title">${local("Настройка подключений", "Connection setup")}</h2>
        <div class="regional-setup-status" data-setup-components></div>
        <label>${local("Песочница Sandboxie", "Sandboxie box")} <select data-setup-box></select></label>
        <div class="regional-actions">
          <button type="button" data-setup-select disabled>${local("Выбрать песочницу", "Use this sandbox")}</button>
        </div>
        <div data-setup-create-row hidden>
          <label>${local("Имя новой песочницы", "New sandbox name")}
            <input data-setup-box-name placeholder="Karnize_NL" maxlength="32" autocomplete="off">
          </label>
          <p class="meta">${local("Создаёт стандартную песочницу. Для EXE действует политика сети Sandboxie и Windows.",
            "Creates a standard sandbox. EXEs follow the Sandboxie and Windows network policy.")}</p>
          <label class="regional-network-choice"><input type="checkbox" data-setup-offline aria-describedby="regional-offline-hint">
            ${local("Создать песочницу без сети (WFP)", "Create an offline sandbox (WFP)")}
          </label>
          <p id="regional-offline-hint" class="meta" hidden>${local("Для автономного режима включите WFP в Sandboxie Plus и повторите проверку.", "For offline mode, enable WFP in Sandboxie Plus and check again.")}</p>
          <button type="button" data-setup-create disabled>${local("Создать песочницу", "Create sandbox")}</button>
        </div>
        <div class="regional-actions">
          <button type="button" data-setup-discover disabled>${local("Найти SOCKS5 Happ", "Find Happ SOCKS5")}</button>
        </div>
        <div data-setup-candidate-row hidden>
          <label>${local("Найденный адрес", "Detected endpoint")} <select data-setup-candidates></select></label>
          <button type="button" data-setup-candidate-use disabled>${local("Использовать адрес", "Use endpoint")}</button>
        </div>
        <label>${local("Локальный прокси из Happ", "Local proxy from Happ")}
          <input data-setup-proxy placeholder="socks5://127.0.0.1:10808" maxlength="128">
        </label>
        <div class="regional-actions">
          <button type="button" data-setup-probe disabled>${local("Проверить адрес", "Verify endpoint")}</button>
          <button type="button" data-setup-apply aria-describedby="regional-proxy-hint" disabled>${local("Сохранить прокси", "Save proxy")}</button>
          <button type="button" data-setup-exit disabled>${local("Подставить IP для Edge", "Use IP for Edge")}</button>
          <button type="button" data-setup-exit-native disabled>${local("Подставить IP для EXE", "Use IP for EXE")}</button>
          <button type="button" data-setup-close>${local("Закрыть", "Close")}</button>
        </div>
        <p id="regional-proxy-hint" class="meta">${local("Чтобы сохранить прокси, сначала подтвердите его выходной IP.", "Verify the proxy exit IP before saving the endpoint.")}</p>
        <p data-setup-message role="status"></p>
      </dialog>
    </div>
    <div id="regional-profiles" hidden>
      <label>${local("Профиль", "Profile")} <select id="regional-active"></select></label>
      <label>${local("Имя профиля", "Profile name")} <input id="regional-name" maxlength="80"></label>
      <button type="button" data-profile="create">${local("Создать", "Create")}</button>
      <button type="button" data-profile="duplicate">${local("Дублировать настройки", "Duplicate settings")}</button>
      <button type="button" data-profile="remove">${local("Убрать из списка", "Remove from list")}</button>
      <button type="button" data-profile="export">${local("Экспорт настроек", "Export settings")}</button>
      <label>${local("Импорт настроек", "Import settings")} <input id="regional-import" type="file" accept=".json,application/json"></label>
    </div>
    <form id="regional-web">
    <fieldset disabled>
      <legend>${local("Веб-профиль Edge", "Edge web profile")}</legend>
      <label>${local("Шаблон", "Preset")} <select name="preset">
        <option value="">${local("Вручную", "Custom")}</option>
        ${Object.keys(regionPresets).map(name => `<option value="${name}">${name}</option>`).join("")}
      </select></label>
      <label>${local("Локаль", "Locale")} <input name="locale" placeholder="en-CA"></label>
      <label>${local("Часовой пояс", "Time zone")} <input name="timezone" placeholder="America/Vancouver"></label>
      <label><input type="checkbox" name="location"> ${local("Тестовая геолокация для исходного сайта", "Test location for the initial site")}</label>
      <label>${local("Широта", "Latitude")} <input name="latitude" type="number" step="any" min="-90" max="90"></label>
      <label>${local("Долгота", "Longitude")} <input name="longitude" type="number" step="any" min="-180" max="180"></label>
      <details>
        <summary>${local("Карта геолокации", "Location map")}</summary>
        <label>${local("Поиск города или страны", "Find a city or country")} <input id="regional-city" list="regional-cities"></label>
        <datalist id="regional-cities">${regionalPlaces.flatMap(({preset, aliases}) => [preset, ...aliases.slice(0,2)]).map(city => `<option value="${city}"></option>`).join("")}</datalist>
        <label>${local("Масштаб", "Zoom")} <input id="regional-map-zoom" type="range" min="1" max="4" step=".5" value="1"></label>
        <div class="regional-map-controls">
          <button type="button" data-map-zoom="-1" aria-label="${local("Уменьшить масштаб", "Zoom out")}">−</button>
          <button type="button" data-map-zoom="1" aria-label="${local("Увеличить масштаб", "Zoom in")}">+</button>
          <button type="button" data-map-reset>${local("Сбросить масштаб", "Reset zoom")}</button>
          <button type="button" data-map-center>${local("К выбранной точке", "Center on selected point")}</button>
          <label><input type="checkbox" data-map-pan> ${local("Перемещение карты", "Pan map")}</label>
        </div>
        <div class="regional-map-viewport">
          <button type="button" class="regional-map" aria-label="${local("Выбрать координаты. Используйте стрелки.", "Pick coordinates. Use the arrow keys.")}">
            <img src="regional-map.png" alt="" draggable="false"><span data-map-pin hidden></span>
          </button>
        </div>
        <small>Natural Earth · <span data-map-position></span></small>
      </details>
      <label>${local("Разрешённый публичный IP (необязательно)", "Allowed public IP (optional)")}
        <input name="expected_exit" placeholder="IPv4 / IPv6" maxlength="64">
      </label>
      <p class="meta">${local("С указанным IP Karnize проверяет выход через Happ и закрывает соединения прокси, если проверка перестаёт проходить.", "With an IP set, Karnize checks Happ egress and closes proxy connections when verification fails.")}</p>
      <label>${local("Запрещённые IP назначения", "Blocked destination IPs")}
        <input name="blocked_ips" maxlength="4096" placeholder="IPv4, IPv6, CIDR">
      </label>
      <p class="meta">${local("Список применяется к этому запуску Edge и требует прокси Happ SOCKS5 и разрешённого выходного IP.",
        "The list applies to this Edge launch and requires a Happ SOCKS5 proxy and an allowed exit IP.")}</p>
      <label>URL <input name="url" type="url" placeholder="https://example.com"></label>
      <p>${local("Трафик браузера использует прокси Happ из настроек.", "Browser traffic uses the Happ proxy from Settings.")}</p>
      <button type="submit" name="action" value="save" formnovalidate>${local("Сохранить регион", "Save region")}</button>
      <button type="submit" name="action" value="web">${local("Открыть сайт", "Open site")}</button>
    </fieldset>
    </form>
    <form id="regional-native">
    <fieldset disabled>
      <legend>${local("Приложения Windows", "Windows apps")}</legend>
      <label>${local("Сохранённые приложения", "Saved applications")}
        <select id="regional-applications"><option value="">${local("Новый EXE", "New EXE")}</option></select>
      </label>
      <div class="regional-actions">
        <button type="button" id="regional-add-app">${local("Добавить в список", "Add to list")}</button>
        <button type="button" id="regional-remove-app">${local("Убрать из списка", "Remove from list")}</button>
      </div>
      <label id="regional-discovered-row" hidden>${local("Найденные приложения", "Detected applications")}
        <select id="regional-discovered"></select>
      </label>
      <label>EXE <input name="exe" placeholder="C:\\Apps\\App.exe"></label>
      <label>${local("Песочница", "Sandbox")} <input name="box" value="Karnize" list="regional-boxes" maxlength="32"></label>
      <datalist id="regional-boxes"></datalist>
      <div class="regional-actions">
        <button type="button" id="regional-discover">${local("Найти приложения", "Find applications")}</button>
        <button type="button" id="regional-browse">${local("Выбрать EXE…", "Choose EXE…")}</button>
        <button type="button" id="regional-list-boxes">${local("Найти песочницы", "Find sandboxes")}</button>
      </div>
      <p class="regional-network-notice">${local("При запуске через сеть Windows обрыв Happ может оставить приложению прямой доступ в интернет.", "With Windows networking, the app may reach the internet directly when Happ disconnects.")}</p>
      <label class="regional-network-choice"><input type="checkbox" name="windows_network">
        ${local("Разрешить этому запуску использовать сеть Windows", "Allow Windows networking for this launch")}
      </label>
      <div class="regional-actions">
        <button type="submit" name="action" value="native" formnovalidate>${local("Запустить EXE", "Launch EXE")}</button>
        <button type="submit" name="action" value="native_offline" formnovalidate>${local("Запустить без сети", "Launch offline")}</button>
        <button type="button" id="regional-sandbox-processes">${local("Проверить процессы песочницы", "Check sandbox processes")}</button>
      </div>
      <details class="regional-happ-native">
        <summary>${local("Запуск EXE через Happ SOCKS5 · экспериментально", "Run EXE through Happ SOCKS5 · experimental")}</summary>
        <p class="meta">${local("Создаёт новую песочницу для этого запуска. Нужны WFP и перехват прокси в Sandboxie Plus.",
          "Creates a new sandbox for this launch. Requires Sandboxie Plus WFP and proxy interception.")}</p>
        <label>${local("Разрешённый выходной IP", "Allowed exit IP")} <input name="native_expected_exit" maxlength="64" placeholder="IPv4 / IPv6"></label>
        <label>${local("Запрещённые IP назначения", "Blocked destination IPs")} <input name="native_blocked_ips" maxlength="4096" placeholder="IPv4, IPv6, CIDR"></label>
        <button type="submit" name="action" value="native_happ" formnovalidate>${local("Создать песочницу и запустить", "Create sandbox and launch")}</button>
      </details>
      <section id="regional-happ-sessions" class="regional-happ-sessions" hidden aria-labelledby="regional-happ-sessions-title">
        <h2 id="regional-happ-sessions-title">${local("Активные сеансы Happ", "Active Happ sessions")}</h2>
        <ul data-happ-session-list></ul>
        <p data-happ-session-message role="status"></p>
      </section>
      <div id="regional-process-snapshot" class="regional-process-snapshot" hidden>
        <p data-process-summary role="status"></p>
        <ul data-process-list></ul>
      </div>
    </fieldset>
    </form>
    <button type="button" id="regional-discard" disabled>${local("Отменить изменения", "Discard changes")}</button>
    <button type="button" id="regional-recover" hidden>${local("Восстановить из копии", "Restore backup")}</button>
    <button type="button" id="regional-restore-draft" hidden>${local("Восстановить черновик удалённого профиля", "Restore draft of a removed profile")}</button>
    <button type="button" id="regional-reload" hidden>${local("Перечитать профили", "Reload profiles")}</button>
    <output role="status"></output>
  </section>`;
}

function regionalHappStatus(state) {
  const local = (ru, en) => S.lang === "en" ? en : ru;
  return {
    allowed: local("Доступ открыт · IP подтверждён", "Network available · exit IP verified"),
    blocked: local("Заблокировано · подключение не подтверждено", "Blocked · connection unverified"),
    paused: local("Сеть отключена вручную", "Network manually paused"),
    closed: local("Сеанс завершён", "Session ended"),
  }[state] || local("Статус неизвестен", "Status unknown");
}

function updateRegionalHappSessions() {
  const section = document.getElementById("regional-happ-sessions");
  if (!section) return;
  const local = (ru, en) => S.lang === "en" ? en : ru;
  const list = section.querySelector("[data-happ-session-list]");
  const sessions = S.regionalHappSessions || [];
  const existing = new Map([...list.children].map(row => [row.dataset.box, row]));
  for (const session of sessions) {
    let row = existing.get(session.box);
    if (!row) {
      row = document.createElement("li");
      row.dataset.box = session.box;
      row.innerHTML = '<div><strong data-session-app></strong><div class="meta" data-session-meta></div>' +
        '<div data-session-status></div></div><div class="regional-actions">' +
        '<button type="button" data-session-network></button><button type="button" data-session-processes></button>' +
        '<button type="button" data-session-restart></button><button type="button" data-session-stop></button></div>';
      list.append(row);
    }
    existing.delete(session.box);
    row.querySelector("[data-session-app]").textContent = session.app;
    const meta = [session.box, session.pid ? `PID ${session.pid}` : "", session.expectedIp,
      session.checkedAt ? new Date(session.checkedAt).toLocaleTimeString() : ""];
    row.querySelector("[data-session-meta]").textContent = meta.filter(Boolean).join(" · ");
    row.querySelector("[data-session-status]").textContent = regionalHappStatus(session.status);
    const network = row.querySelector("[data-session-network]");
    network.dataset.sessionNetwork = session.status === "paused" ? "resume" : "pause";
    network.textContent = network.dataset.sessionNetwork === "resume"
      ? local("Проверить и вернуть сеть", "Verify and restore network")
      : local("Отключить сеть", "Pause network");
    const busy = row.dataset.busy === "true";
    for (const control of row.querySelectorAll("button")) control.disabled = busy;
    row.querySelector("[data-session-processes]").textContent = local("Процессы", "Processes");
    row.querySelector("[data-session-restart]").textContent = local("Перезапустить", "Restart");
    row.querySelector("[data-session-stop]").textContent = local("Завершить сеанс", "End session");
  }
  for (const row of existing.values()) row.remove();
  section.hidden = !sessions.length;
}

function updateRegionalNetwork() {
  updateRegionalHappSessions();
  const panel = document.getElementById("regional-network");
  if (panel && S.settings) {
    const checkedAt = S.happ?.checkedAt ? new Date(S.happ.checkedAt).toLocaleTimeString() : "";
    const route = ["active", "starting", "stopping", "stopped"].includes(S.routerStatus)
      ? t("router_" + S.routerStatus) : "";
    const gate = panel.querySelector("[data-regional-web-network]");
    gate.hidden = !S.regionalWebNetwork;
    const en = S.lang === "en";
    gate.textContent = S.regionalWebNetwork === "allowed"
      ? (en ? "Edge · proxy exit IP verified" : "Edge · выходной IP прокси подтверждён")
      : (en ? "Edge · proxy connections blocked" : "Edge · соединения через прокси заблокированы");
    const elapsed = S.happ?.durationMs ? S.happ.durationMs + " ms" : "";
    panel.querySelector("[data-op=check_happ_now]").disabled = Boolean(S.happ?.checking) || !S.settings.happ_proxy;
    panel.querySelector("[data-regional-observation]").innerHTML = happTile() +
      '<p>' + [S.settings.happ_proxy, checkedAt, elapsed, route].filter(Boolean).map(esc).join(" · ") + '</p>';
  }
}

async function loadRegionalForm() {
  const form = document.getElementById("regional-form");
  const web = form.querySelector("#regional-web");
  const native = form.querySelector("#regional-native");
  const fields = web.elements;
  updateRegionalNetwork();
  let pending = false;
  let active = "";
  let revision = "";
  const recover = form.querySelector("#regional-recover");
  const reload = form.querySelector("#regional-reload");
  const restoreDraft = form.querySelector("#regional-restore-draft");
  let deletedDrafts = [];
  let baseline;
  const manager = form.querySelector("#regional-profiles");
  const picker = form.querySelector("#regional-active");
  const name = form.querySelector("#regional-name");
  const discard = form.querySelector("#regional-discard");
  function values() {
    return { locale: fields.locale.value.trim(), timezone: fields.timezone.value.trim(),
      location: fields.location.checked ? {
        latitude: fields.latitude.valueAsNumber, longitude: fields.longitude.valueAsNumber,
      } : null };
  }
  function equal(left, right) {
    return JSON.stringify(left) === JSON.stringify(right);
  }
  function changes() {
    updatePin();
    if (!baseline) return;
    const profile = values();
    const dirty = !equal(profile, baseline.profile) || name.value !== baseline.name;
    if (dirty) regionalDrafts.set(active, {base: baseline, name:name.value, profile, lat:fields.latitude.value, lng:fields.longitude.value});
    else regionalDrafts.delete(active);
    discard.disabled = !dirty;
    output.textContent = dirty ? local("Есть несохранённые изменения.", "Unsaved changes.") : "";
  }
  function accept(data, restore = false) {
    const registry = data.profiles;
    const previous = active;
    active = registry?.active ?? "";
    revision = registry?.revision ?? "";
    if (previous !== active) {
      fields.url.value = "";
      fields.expected_exit.value = "";
      fields.blocked_ips.value = "";
      native.elements.native_expected_exit.value = "";
      native.elements.native_blocked_ips.value = "";
      form.querySelector("#regional-city").value = "";
      resetMap();
      form.querySelector("#regional-applications").value = "";
      updateApplicationButton();
      native.elements.windows_network.checked = false;
      native.elements.exe.value = "";
      native.elements.box.value = native.elements.box.defaultValue;
      form.querySelector("#regional-process-snapshot").hidden = true;
    }
    recover.hidden = reload.hidden = true;
    if (registry) {
      const currentIDs = new Set(registry.items.map(p => p.id));
      deletedDrafts = [...regionalDrafts.keys()].filter(id => !currentIDs.has(id));
      restoreDraft.hidden = deletedDrafts.length === 0;
      const nameKey = p => p.name.trim().replace(/\s+/gu, " ").normalize("NFC").toLowerCase();
      const names = new Map();
      const entries = registry.items.map(p => {
        const key = nameKey(p);
        names.set(key, (names.get(key) ?? 0) + 1);
        return {p, key};
      });
      const options = document.createDocumentFragment();
      for (const {p, key} of entries) {
        options.append(new Option(names.get(key) > 1 ? `${p.name} · ${p.id.slice(0,8)}` : p.name, p.id));
      }
      picker.replaceChildren(options);
      picker.value = active;
      name.value = registry.items.find(p => p.id === active).name;
      manager.hidden = false;
    }
    apply(data.profile);
    baseline = { profile: values(), name: name.value };
    const regionalDraft = regionalDrafts.get(active);
    if (restore && regionalDraft) {
      const choose = (label, original, saved, draft) => {
        if (equal(original, draft)) return saved;
        if (equal(original, saved) || equal(saved, draft)) return draft;
        return confirm(local("Изменения в двух окнах", "Changes in two windows") + " · " + label +
          "\n" + local("Сохранено", "Saved") + " · " + JSON.stringify(saved) +
          "\n" + local("Ваш черновик", "Your draft") + " · " + JSON.stringify(draft) +
          "\n" + local("OK — использовать черновик. Отмена — использовать сохранённое значение.",
            "OK — use draft. Cancel — use saved value.")) ? draft : saved;
      };
      const original = regionalDraft.base;
      const incoming = baseline.profile;
      const edited = regionalDraft.profile;
      const location = choose(local("Координаты", "Coordinates"), original.profile.location, incoming.location, edited.location);
      name.value = choose(local("Имя профиля", "Profile name"), original.name, baseline.name, regionalDraft.name);
      apply({
        locale: choose(local("Локаль", "Locale"), original.profile.locale, incoming.locale, edited.locale),
        timezone: choose(local("Часовой пояс", "Time zone"), original.profile.timezone, incoming.timezone, edited.timezone),
        location,
      });
      if (location && location === edited.location) {
        fields.latitude.value = regionalDraft.lat;
        fields.longitude.value = regionalDraft.lng;
      }
    }
    changes();
  }
  async function profileAction(payload) {
    if (revision) payload.revision = revision;
    const r = await fetch("/api/region", { method:"POST", headers:{"Content-Type":"application/json"},
      body:JSON.stringify(payload) });
    const data = await r.json();
    if (r.status === 409 && ["save", "select", "create", "duplicate", "remove", "import", "web"].includes(payload.action)) reload.hidden = false;
    if (!r.ok) throw new Error(data.error || r.statusText);
    return data;
  }
  async function manage(payload) {
    if (pending) { picker.value = active; return; }
    const unlock = lockControls();
    try {
      const result = await profileAction(payload);
      if (!form.isConnected) return;
      if (payload.action === "remove") regionalDrafts.delete(payload.id);
      accept(result, payload.action !== "recover");
      webBox.disabled = false;
    } catch (error) {
      picker.value = active;
      output.textContent = error.message;
    } finally { unlock(); if (baseline) webBox.disabled = false; }
  }
  const output = form.querySelector("output");
  const webBox = form.querySelector("fieldset");
  const boxes = Array.from(form.querySelectorAll("fieldset"));
  function lockControls() {
    pending = true;
    if (mapPointer !== null && map.hasPointerCapture(mapPointer)) map.releasePointerCapture(mapPointer);
    mapPointer = null;
    panStart = null;
    const controls = [...form.querySelectorAll("fieldset, #regional-profiles input, #regional-profiles select, #regional-profiles button, #regional-discard, #regional-recover, #regional-reload, #regional-restore-draft")];
    const states = controls.map(control => control.disabled);
    controls.forEach(control => { control.disabled = true; });
    return () => {
      pending = false;
      controls.forEach((control, index) => { control.disabled = states[index]; });
      discard.disabled = !regionalDrafts.has(active);
    };
  }
  const local = (ru, en) => S.lang === "en" ? en : ru;
  const map = form.querySelector(".regional-map");
  const viewport = map.closest(".regional-map-viewport");
  const zoom = form.querySelector("#regional-map-zoom");
  const pan = form.querySelector("[data-map-pan]");
  const pin = map.querySelector("[data-map-pin]");
  const position = form.querySelector("[data-map-position]");
  function updatePin() {
    const lat = fields.latitude.valueAsNumber, lon = fields.longitude.valueAsNumber;
    pin.hidden = !fields.location.checked || !Number.isFinite(lat) || !Number.isFinite(lon);
    if (!pin.hidden) {
      pin.style.left = `${(lon+180)/3.6}%`;
      pin.style.top = `${(90-lat)/1.8}%`;
    }
    position.textContent = pin.hidden ? "" : `${lat.toFixed(5)}, ${lon.toFixed(5)}`;
  }
  let mapPointer = null;
  let panStart = null;
  function setZoom(value, x = viewport.clientWidth / 2, y = viewport.clientHeight / 2) {
    const old = Number(zoom.value);
    zoom.value = String(Math.max(1, Math.min(4, value)));
    const scale = Number(zoom.value) / old;
    const left = (viewport.scrollLeft + x) * scale - x;
    const top = (viewport.scrollTop + y) * scale - y;
    map.style.width = `${Number(zoom.value) * 100}%`;
    viewport.scrollTo(left, top);
  }
  function resetMap() {
    setZoom(1);
    viewport.scrollTo(0, 0);
    pan.checked = false;
  }
  function selectPoint(lat,lon) {
    if (pending || !baseline || !form.isConnected) return;
    fields.location.checked = true;
    fields.latitude.value = Math.max(-90,Math.min(90,lat)).toFixed(5);
    fields.longitude.value = Math.max(-180,Math.min(180,lon)).toFixed(5);
    fields.preset.value = "";
    locationChanged();
    changes();
  }
  function pointerPoint(event) {
    const rect=map.getBoundingClientRect();
    selectPoint(90 - (event.clientY-rect.top)/rect.height*180,
      (event.clientX-rect.left)/rect.width*360-180);
  }
  map.addEventListener("pointerdown",event => {
    if (pending || event.button !== 0 || !event.isPrimary) return;
    mapPointer = event.pointerId;
    map.setPointerCapture(event.pointerId);
    if (pan.checked || event.shiftKey) {
      panStart = {x:event.clientX, y:event.clientY, left:viewport.scrollLeft, top:viewport.scrollTop};
    } else {
      pointerPoint(event);
    }
  });
  map.addEventListener("pointermove",event => {
    if (pending || !map.hasPointerCapture(event.pointerId)) return;
    if (panStart) {
      viewport.scrollTo(panStart.left + panStart.x - event.clientX, panStart.top + panStart.y - event.clientY);
    } else {
      pointerPoint(event);
    }
  });
  map.addEventListener("lostpointercapture", event => {
    if (mapPointer === event.pointerId) {
      mapPointer = null;
      panStart = null;
    }
  });
  map.addEventListener("keydown",event => {
    const delta = {ArrowUp:[1,0],ArrowDown:[-1,0],ArrowLeft:[0,-1],ArrowRight:[0,1]}[event.key];
    if (!delta) return;
    event.preventDefault();
    if (pending) return;
    if (pan.checked || event.shiftKey) {
      viewport.scrollBy(delta[1] * 40, -delta[0] * 40);
    } else {
      selectPoint((fields.latitude.valueAsNumber || 0)+delta[0],(fields.longitude.valueAsNumber || 0)+delta[1]);
    }
  });
  zoom.addEventListener("input", () => {
    if (!pending) map.style.width = `${Number(zoom.value) * 100}%`;
  });
  for (const button of form.querySelectorAll("[data-map-zoom]")) {
    button.addEventListener("click", () => {
      if (!pending) setZoom(Number(zoom.value) + Number(button.dataset.mapZoom) / 2);
    });
  }
  viewport.addEventListener("wheel", event => {
    if (pending || !event.altKey || !event.deltaY) return;
    event.preventDefault();
    const rect = viewport.getBoundingClientRect();
    setZoom(Number(zoom.value) - Math.sign(event.deltaY) / 2, event.clientX - rect.left, event.clientY - rect.top);
  }, {passive:false});
  form.querySelector("[data-map-reset]").addEventListener("click", () => {
    if (!pending) resetMap();
  });
  form.querySelector("[data-map-center]").addEventListener("click", () => {
    if (pending || pin.hidden) return;
    viewport.scrollTo(pin.offsetLeft - viewport.clientWidth / 2, pin.offsetTop - viewport.clientHeight / 2);
  });
  form.querySelector("#regional-city").addEventListener("change",event => {
    if (pending) return;
    const query = event.target.value.trim().toLowerCase();
    if (!query) return;
    const terms = place => [place.preset, ...place.aliases].map(term => term.toLowerCase());
    const exact = regionalPlaces.filter(place => terms(place).includes(query));
    const matches = exact.length ? exact : regionalPlaces.filter(place => terms(place).some(term => term.includes(query)));
    if (matches.length !== 1) {
      output.textContent = matches.length
        ? local("Найдено несколько мест. Уточните город.", "Multiple places found. Specify the city.")
        : local("Место не найдено в офлайн-списке.", "No place found in the offline list.");
      return;
    }
    const {preset} = matches[0];
    const [locale, timezone, latitude, longitude] = regionPresets[preset];
    apply({locale, timezone, location:{latitude, longitude}});
    changes();
  });
  const setup = form.querySelector("#regional-setup");
  const setupTrigger = form.querySelector("#regional-open-setup");
  const setupUI = Object.fromEntries(["components", "box", "select", "box-name", "create-row", "create", "offline", "discover", "candidate-row", "candidates", "candidate-use", "proxy", "probe", "apply", "exit", "exit-native", "close", "message"]
    .map(key => [key, setup.querySelector(`[data-setup-${key}]`)]));
  let setupBusy = false;
  let setupLoaded = false;
  let sandboxCreationAvailable = false;
  let sandboxWFPAvailable = false;
  let previousProxy = "";
  let discoveredProxy = "";
  let verifiedProxy = null;

  function updateSetupControls() {
    const verified = Boolean(verifiedProxy && verifiedProxy.input === setupUI.proxy.value.trim());
    setup.querySelector("#regional-offline-hint").hidden = !setupLoaded || sandboxWFPAvailable;
    setup.querySelector("#regional-proxy-hint").hidden = verified;
    setupUI.discover.disabled = setupBusy || !setupLoaded;
    setupUI["candidate-row"].hidden = setupUI.candidates.options.length === 0;
    setupUI.candidates.disabled = setupBusy;
    setupUI["candidate-use"].disabled = setupBusy || !setupUI.candidates.value;
    setupUI.proxy.disabled = setupBusy || !setupLoaded;
    setupUI.probe.disabled = setupBusy || !setupLoaded || !setupUI.proxy.value.trim();
    setupUI.apply.disabled = setupBusy || !verified;
    setupUI.exit.disabled = setupBusy || !verified || previousProxy !== verifiedProxy.proxy;
    setupUI["exit-native"].disabled = setupUI.exit.disabled || !previousProxy.startsWith("socks5://");
    setupUI.select.disabled = setupBusy || !setupUI.box.value;
    setupUI.box.disabled = setupBusy || !setupUI.box.options.length;
    setupUI["create-row"].hidden = !sandboxCreationAvailable;
    setupUI["box-name"].disabled = setupBusy || !sandboxCreationAvailable;
    setupUI.offline.disabled = setupBusy || !sandboxWFPAvailable;
    setupUI.create.disabled = setupBusy || !sandboxCreationAvailable || !setupUI["box-name"].value.trim();
    setupUI.close.disabled = setupBusy;
  }

  async function setupRequest(action, extra = {}) {
    const proxy = setupUI.proxy.value.trim();
    const response = await fetch("/api/region", {method:"POST", headers:{"Content-Type":"application/json"},
      body:JSON.stringify({action, proxy, previous_proxy:previousProxy, ...extra})});
    const result = await response.json();
    if (!response.ok) throw new Error(result.error);
    return result;
  }

  function setupError(error) {
    const errors = {
      invalid_happ_proxy: local("Укажите локальный HTTP или SOCKS5 прокси с портом.", "Enter a local HTTP or SOCKS5 proxy with a port."),
      happ_discovery_unavailable: local("Windows не предоставила список локальных подключений. Введите адрес из Happ вручную.",
        "Windows did not provide the list of local listeners. Enter the endpoint from Happ manually."),
      happ_proxy_unverified: local("Два сервиса не подтвердили один выходной IP. Проверьте подключение и адрес прокси в Happ.",
        "Two services did not confirm the same exit IP. Check the connection and proxy endpoint in Happ."),
      happ_ip_sources_unavailable: local("Для проверки нужны ответы двух сервисов IP. Проверьте доступность прокси и повторите проверку.", "Two IP services must respond. Check the proxy and retry."),
      happ_ip_mismatch: local("Сервисы вернули разные выходные IP одного семейства.", "The services returned different exit IPs in the same family."),
      happ_ip_family_mismatch: local("Сервис вернул IP другого семейства. Маршрут не подтверждён.", "An IP service returned the wrong address family. The route is unverified."),
      happ_exit_changed: local("Выходной IP изменился. Проверьте подключение заново.", "The exit IP changed. Verify the connection again."),
      happ_proxy_owner_unverified: local("Владелец порта Happ изменился или не подтверждён. Повторите поиск.", "The Happ port owner changed or could not be verified. Search again."),
      happ_proxy_changed: local("Настройки изменились в другом окне. Откройте настройку заново.",
        "Settings changed in another window. Reopen setup."),
      invalid_sandbox_name: local("Введите имя из латинских букв, цифр или подчёркиваний. Системные имена зарезервированы.",
        "Use letters A–Z, digits or underscores. System names are reserved."),
      sandbox_name_exists: local("Песочница или раздел конфигурации с таким именем уже существует.",
        "A sandbox or configuration section with this name already exists."),
      sandbox_creation_unavailable: local("Нужны работающая служба Sandboxie и SbieIni.exe.",
        "Creation requires the running Sandboxie service and SbieIni.exe."),
      sandbox_config_unavailable: local("Не удалось прочитать конфигурацию Sandboxie.",
        "Could not read the Sandboxie configuration."),
      sandbox_write_failed: local("Sandboxie не приняла изменение. Проверьте права на изменение конфигурации.",
        "Sandboxie rejected the update. Check configuration edit permissions."),
      sandbox_wfp_unavailable: local("Драйвер Sandboxie не подтвердил WFP или служба фильтрации Windows не запущена.",
        "The Sandboxie driver did not report WFP, or the Windows filtering service is unavailable."),
      sandbox_offline_unverified: local("Настройки блокировки сети в песочнице не подтверждены. Проверьте конфигурацию Sandboxie.",
        "The sandbox network block settings were not verified. Check Sandboxie configuration."),
      sandbox_creation_unverified: local("Создание не подтверждено. Проверьте список в Sandboxie Plus перед повторной попыткой.",
        "Creation is unconfirmed. Check Sandboxie Plus before retrying."),
      happ_proxy_save_failed: local("Не удалось записать настройки Karnize.", "Could not write Karnize settings."),
    };
    return errors[error.message] || local("Проверка не удалась. Повторите попытку.", "Check failed. Try again.");
  }

  setupTrigger.addEventListener("click", async () => {
    if (pending || setupBusy) return;
    setupBusy = true;
    setupLoaded = false;
    sandboxCreationAvailable = false;
    sandboxWFPAvailable = false;
    setupUI.offline.checked = false;
    setupUI["box-name"].value = "";
    previousProxy = "";
    discoveredProxy = "";
    verifiedProxy = null;
    setupUI.components.replaceChildren();
    setupUI.box.replaceChildren();
    setupUI.proxy.value = "";
    setupUI.candidates.replaceChildren();
    setupUI.message.textContent = local("Проверяем компоненты…", "Checking components…");
    updateSetupControls();
    setup.showModal();
    try {
      const result = await setupRequest("setup_status");
      if (!setup.open || !form.isConnected) return;
      const status = result.setup;
      sandboxCreationAvailable = Boolean(status.sandboxieCanCreate);
      sandboxWFPAvailable = Boolean(status.sandboxieWFP);
      const service = {
        running: local("работает", "running"), stopped: local("остановлена", "stopped"),
        missing: local("отсутствует", "missing"), transitioning: local("меняет состояние", "transitioning"),
        unknown: local("состояние неизвестно", "status unknown"),
      };
      const driverIssues = {
        dll_incompatible: local("несовместимая архитектура или формат SbieDll.dll", "incompatible SbieDll.dll architecture or format"),
        dll_load_failed: local("не удалось загрузить SbieDll.dll", "could not load SbieDll.dll"),
        driver_api_unavailable: local("в SbieDll.dll отсутствует API проверки возможностей", "SbieDll.dll lacks the feature query API"),
        driver_access_denied: local("драйвер отказал в доступе", "driver denied access"),
        driver_query_failed: local("запрос возможностей драйвера завершился ошибкой", "driver feature query failed"),
      };
      const available = local("доступно", "available");
      const unreported = local("драйвер не сообщает о поддержке", "driver does not report support");
      const unknown = local("состояние неизвестно", "status unknown");
      const driverIssue = driverIssues[status.sandboxieDriverIssue] || (status.sandboxieFound && !status.sandboxieDriverIssue ? "" : unknown);
      const wfpSetting = {
        disabled: local("выключено в Sandboxie Plus. Включите ограничение сети через WFP в глобальных настройках Sandboxie",
          "disabled in Sandboxie Plus. Enable Windows Filtering Platform in Sandboxie global settings"),
        enabled: local("включено в настройках, но драйвер ещё не подтвердил WFP. Проверьте драйвер в Sandboxie Plus и повторите проверку",
          "enabled in settings, but the driver has not reported WFP. Check the driver in Sandboxie Plus and retry"),
      };
      const wfp = sandboxWFPAvailable ? available : driverIssue || (status.sandboxieWFPReported
        ? local("проверьте службу BFE", "check the BFE service") : wfpSetting[status.sandboxieWFPSetting] || unreported);
      const interception = status.sandboxieInterception ? available : driverIssue || (status.sandboxieProxyReported
        ? local("драйвер не подтвердил сертификат", "driver did not confirm the certificate")
        : local("драйвер не сообщил о возможности Net Proxy. Проверьте сертификат и доступные функции в Sandboxie Plus",
          "the driver did not report Net Proxy. Check the certificate and available features in Sandboxie Plus"));
      for (const [label, value] of [
        ["Sandboxie Start.exe", status.sandboxieFound],
        [local("Служба Sandboxie", "Sandboxie service"), service[status.sandboxieService] || unknown],
        [local("Служба фильтрации Windows (BFE)", "Windows filtering service (BFE)"), service[status.windowsFiltering] || unknown],
        ["Sandboxie WFP", wfp],
        [local("Перехват SOCKS5 в Sandboxie", "Sandboxie SOCKS5 interception"), interception],
        ["Node.js", status.nodeAvailable],
        [local("Файлы браузерного модуля", "Browser module files"), status.browserFiles],
      ]) {
        const row = document.createElement("p");
        row.textContent = `${label} · ${typeof value === "boolean" ? value ? local("найдено", "found") : local("не найдено", "not found") : value}`;
        setupUI.components.append(row);
      }
      const boxes = status.sandboxieBoxes || [];
      setupUI.box.replaceChildren(...boxes.map(box => new Option(box)));
      const selected = boxes.find(box => box.toLowerCase() === native.elements.box.value.trim().toLowerCase());
      if (selected) setupUI.box.value = selected;
      else if (boxes.length !== 1) setupUI.box.selectedIndex = -1;
      previousProxy = result.proxy;
      setupUI.proxy.value = previousProxy;
      setupLoaded = true;
      setupUI.message.textContent = status.sandboxieError || (!boxes.length
        ? local("Песочницы не обнаружены. Проверьте их в Sandboxie Plus.", "No sandboxes were found. Check Sandboxie Plus.")
        : "");
    } catch (error) {
      setupUI.message.textContent = setupError(error);
    } finally { setupBusy = false; updateSetupControls(); }
  });

  setupUI["box-name"].addEventListener("input", updateSetupControls);
  setupUI.create.addEventListener("click", async () => {
    if (setupUI.create.disabled) return;
    const box = setupUI["box-name"].value.trim();
    const offline = setupUI.offline.checked;
    setupBusy = true;
    updateSetupControls();
    setupUI.message.textContent = local("Создаём песочницу…", "Creating sandbox…");
    try {
      const result = await setupRequest("setup_create_sandbox", offline ? {box, offline:true} : {box});
      if (!setup.open || !form.isConnected) return;
      if (![...setupUI.box.options].some(option => option.value === result.box)) {
        setupUI.box.add(new Option(result.box));
      }
      setupUI.box.value = result.box;
      setupUI["box-name"].value = "";
      setupUI.message.textContent = `${local("Песочница создана", "Sandbox created")} · ${result.box}`;
    } catch (error) {
      setupUI.message.textContent = setupError(error);
    } finally { setupBusy = false; updateSetupControls(); }
  });

  setupUI.discover.addEventListener("click", async () => {
    if (setupUI.discover.disabled) return;
    setupBusy = true;
    setupUI.candidates.replaceChildren();
    updateSetupControls();
    setupUI.message.textContent = local("Ищем локальный SOCKS5 Happ…", "Looking for a local Happ SOCKS5 endpoint…");
    try {
      const result = await setupRequest("setup_discover_happ");
      if (!setup.open || !form.isConnected) return;
      for (const candidate of result.candidates) {
        setupUI.candidates.add(new Option(`${candidate.endpoint} · ${candidate.process}`, candidate.endpoint));
      }
      if (setupUI.candidates.options.length) {
        setupUI.message.textContent = local("Выберите найденный адрес, затем проверьте выходной IP.", "Choose a detected endpoint, then verify its exit IP.");
      } else {
        const reason = result.scanIncomplete ? local("Проверка портов завершилась не полностью.", "The port scan was incomplete.")
          : result.loopbackDetected ? local("Найден локальный порт Happ. Проверка SOCKS5 без пароля не прошла.", "A Happ listener was found. Unauthenticated SOCKS5 did not verify.")
          : result.processDetected ? local("Процесс Happ обнаружен. Связанный локальный TCP-порт не найден.", "A Happ process was found. No associated local TCP listener was detected.")
          : local("Процесс Happ не обнаружен.", "No Happ process was detected.");
        setupUI.message.textContent = reason + " " + local(
          "Подключите Happ в режиме с локальным прокси. Если Happ показывает адрес, введите его и нажмите «Проверить».",
          "Connect Happ in a mode with a local proxy. If Happ displays an endpoint, enter it and select Verify.");
      }
    } catch (error) {
      setupUI.message.textContent = setupError(error);
    } finally { setupBusy = false; updateSetupControls(); }
  });
  setupUI["candidate-use"].addEventListener("click", () => {
    if (setupUI["candidate-use"].disabled) return;
    setupUI.proxy.value = setupUI.candidates.value;
    discoveredProxy = setupUI.candidates.value;
    verifiedProxy = null;
    updateSetupControls();
    setupUI.proxy.focus();
  });
  setupUI.candidates.addEventListener("change", updateSetupControls);

  setupUI.proxy.addEventListener("input", updateSetupControls);
  setupUI.box.addEventListener("change", updateSetupControls);
  setupUI.close.addEventListener("click", () => setup.close());
  setup.addEventListener("cancel", event => { if (setupBusy) event.preventDefault(); });
  setupUI.select.addEventListener("click", () => {
    native.elements.box.value = setupUI.box.value;
    form.querySelector("#regional-process-snapshot").hidden = true;
    native.elements.windows_network.checked = false;
    setup.close();
    output.textContent = local("Песочница выбрана для текущего запуска.", "Sandbox selected for the current launch.");
  });
  async function checkSetupProxy(apply) {
    if (setupBusy || (apply && setupUI.apply.disabled)) return;
    const input = setupUI.proxy.value.trim();
    const expectedExit = verifiedProxy?.ip;
    verifiedProxy = null;
    setupBusy = true;
    updateSetupControls();
    setupUI.message.textContent = local("Проверяем выход через прокси…", "Checking proxy egress…");
    try {
      const result = await setupRequest(apply ? "setup_apply" : "setup_probe", apply
        ? {expected_exit: expectedExit, discovered_proxy: input === discoveredProxy} : {});
      if (!setup.open || !form.isConnected) return;
      verifiedProxy = {...result, input};
      if (apply) previousProxy = result.proxy;
      setupUI.message.textContent = `${apply ? local("Прокси сохранён", "Proxy saved") : local("Выходной IP подтверждён", "Exit IP verified")} · ${result.ip}`;
    } catch (error) {
      setupUI.message.textContent = setupError(error);
    } finally { setupBusy = false; updateSetupControls(); }
  }
  setupUI.probe.addEventListener("click", () => checkSetupProxy(false));
  setupUI.apply.addEventListener("click", () => checkSetupProxy(true));
  setupUI.exit.addEventListener("click", () => {
    if (setupUI.exit.disabled) return;
    fields.expected_exit.value = verifiedProxy.ip;
    setup.close();
  });

  setupUI["exit-native"].addEventListener("click", () => {
    if (setupUI["exit-native"].disabled) return;
    native.elements.native_expected_exit.value = verifiedProxy.ip;
    native.querySelector(".regional-happ-native").open = true;
    setup.close();
    native.elements.native_expected_exit.focus();
  });

  function chooseExport() {
    const trigger = document.activeElement;
    const dialog = document.createElement("dialog");
    dialog.className = "regional-dialog";
    dialog.setAttribute("aria-labelledby", "regional-export-title");
    const title = document.createElement("h2");
    title.id = "regional-export-title";
    title.textContent = local("Экспорт настроек", "Export settings");
    const choices = document.createElement("form");
    choices.method = "dialog";
    for (const [value, label] of [
      ["draft", local("Экспортировать черновик", "Export draft")],
      ["saved", local("Экспортировать сохранённое", "Export saved settings")],
      ["save", local("Сохранить и экспортировать", "Save and export")],
      ["cancel", local("Отмена", "Cancel")],
    ]) {
      const button = document.createElement("button");
      button.type = "submit";
      button.value = value;
      button.textContent = label;
      if (value === "saved") button.autofocus = true;
      choices.append(button);
    }
    dialog.append(title, choices);
    form.append(dialog);
    return new Promise(resolve => {
      dialog.addEventListener("close", () => {
        const answer = dialog.returnValue;
        dialog.remove();
        if (trigger?.isConnected) trigger.focus();
        resolve(answer);
      }, {once:true});
      dialog.showModal();
    });
  }

  const appPicker = form.querySelector("#regional-applications");
  const saveApp = form.querySelector("#regional-add-app");
  let savedApplications = [];
  let detectedApplications = [];
  const detectedPicker = form.querySelector("#regional-discovered");
  detectedPicker.addEventListener("change", () => {
    const entry = detectedApplications.find(app => app.path === detectedPicker.value);
    if (!entry) return;
    chooseApplicationPath(entry.path);
  });
  form.querySelector("#regional-discover").addEventListener("click", async () => {
    if (pending) return;
    const unlock = lockControls();
    try {
      const result = await profileAction({action:"discover_applications"});
      if (!form.isConnected) return;
      detectedApplications = result.applications;
      detectedPicker.replaceChildren(new Option(local("Выбрать приложение", "Choose an application"), ""));
      for (const app of detectedApplications) detectedPicker.add(new Option(app.name, app.path));
      form.querySelector("#regional-discovered-row").hidden = !detectedApplications.length;
      output.textContent = detectedApplications.length
        ? local("Выберите найденное приложение.", "Select a detected application.")
        : local("Приложения в App Paths не найдены. Выберите EXE вручную.", "No apps were found in App Paths. Choose an EXE manually.");
    } catch (error) {
      output.textContent = error.message;
    } finally { unlock(); }
  });
  function renderApplications(applications, selected = "") {
    savedApplications = applications;
    appPicker.replaceChildren(new Option(local("Новый EXE", "New EXE"), ""));
    for (const app of applications) {
      appPicker.add(new Option(`${app.name} · ${app.box}`, app.id));
    }
    appPicker.value = selected;
    updateApplicationButton();
  }

  function updateApplicationButton() {
    saveApp.textContent = appPicker.value
      ? local("Сохранить приложение", "Save application")
      : local("Добавить в список", "Add to list");
  }

  function chooseApplicationPath(path) {
    if (appPicker.value) {
      appPicker.value = "";
      appPicker.dispatchEvent(new Event("change"));
    } else if (native.elements.exe.value && native.elements.exe.value !== path) {
      native.elements.native_expected_exit.value = "";
      native.elements.native_blocked_ips.value = "";
    }
    native.elements.exe.value = path;
    native.elements.windows_network.checked = false;
  }

  appPicker.addEventListener("change", () => {
    const app = savedApplications.find(entry => entry.id === appPicker.value);
    native.elements.exe.value = app?.path ?? "";
    native.elements.box.value = app?.box ?? native.elements.box.defaultValue;
    native.elements.native_expected_exit.value = app?.expectedExit ?? "";
    native.elements.native_blocked_ips.value = app?.blockedIPs ?? "";
    updateApplicationButton();
    form.querySelector("#regional-process-snapshot").hidden = true;
    native.elements.windows_network.checked = false;
  });

  async function updateApplications(action) {
    if (pending) return;
    const id = appPicker.value;
    if (action === "application_remove" && !id) return;
    const target = native.elements.exe.value.trim();
    const box = native.elements.box.value.trim();
    const name = savedApplications.find(app => app.id === id && app.path === target)?.name
      ?? detectedApplications.find(app => app.path === target)?.name;
    const expected_exit = native.elements.native_expected_exit.value.trim();
    const blocked_ips = native.elements.native_blocked_ips.value.trim();
    const unlock = lockControls();
    try {
      const result = await profileAction({action, id, target, box, name, expected_exit, blocked_ips});
      if (!form.isConnected) return;
      if (!Array.isArray(result.applications)) return;
      renderApplications(result.applications,
        action === "application_add" ? result.applications.at(-1)?.id : action === "application_update" ? id : "");
      if (action !== "applications") appPicker.dispatchEvent(new Event("change"));
    } catch (error) {
      output.textContent = error.message;
    } finally { unlock(); }
  }

  saveApp.addEventListener("click", () => updateApplications(appPicker.value ? "application_update" : "application_add"));
  form.querySelector("#regional-remove-app").addEventListener("click", () => updateApplications("application_remove"));

  const processSnapshot = form.querySelector("#regional-process-snapshot");
  const happSessions = form.querySelector("#regional-happ-sessions");
  const sessionMessage = happSessions.querySelector("[data-happ-session-message]");
  function confirmHappLifecycle(box, restart) {
    const trigger = document.activeElement;
    const dialog = document.createElement("dialog");
    dialog.className = "regional-dialog";
    dialog.setAttribute("aria-label", local("Подтверждение действия", "Confirm session action"));
    const heading = document.createElement("h2");
    heading.textContent = restart ? local("Перезапустить сеанс?", "Restart session?") :
      local("Завершить сеанс?", "End session?");
    const notice = document.createElement("p");
    notice.textContent = `${box} · ${local("Все процессы этой песочницы будут закрыты. Сохраните изменения перед подтверждением.",
      "All processes in this sandbox will close. Save your changes before confirming.")}`;
    const controls = document.createElement("form");
    controls.method = "dialog";
    const cancel = document.createElement("button");
    cancel.type = "submit";
    cancel.value = "cancel";
    cancel.autofocus = true;
    cancel.textContent = local("Отмена", "Cancel");
    const act = document.createElement("button");
    act.type = "submit";
    act.value = "confirmed";
    act.textContent = restart ? local("Перезапустить", "Restart") : local("Завершить сеанс", "End session");
    controls.append(cancel, act);
    dialog.append(heading, notice, controls);
    form.append(dialog);
    return new Promise(resolve => {
      dialog.addEventListener("close", () => {
        const confirmed = dialog.returnValue === "confirmed";
        dialog.remove();
        if (trigger?.isConnected) trigger.focus();
        resolve(confirmed);
      }, {once: true});
      dialog.showModal();
    });
  }

  happSessions.addEventListener("click", async event => {
    const button = event.target.closest("[data-session-network], [data-session-processes], [data-session-restart], [data-session-stop]");
    if (!button || pending) return;
    const row = button.closest("[data-box]");
    if (!row || row.dataset.busy === "true") return;
    const box = row.dataset.box;
    if (button.hasAttribute("data-session-processes")) {
      await inspectSandbox(box);
      return;
    }
    const restart = button.hasAttribute("data-session-restart");
    const stop = button.hasAttribute("data-session-stop");
    row.dataset.busy = "true";
    try {
      if ((restart || stop) && !await confirmHappLifecycle(box, restart)) return;
      if (!row.isConnected) return;
      updateRegionalHappSessions();
      const action = restart ? "native_happ_restart" : stop ? "native_happ_stop" :
        button.dataset.sessionNetwork === "resume" ? "native_happ_resume" : "native_happ_pause";
      const result = await profileAction({action, box});
      if (!form.isConnected) return;
      if (stop || restart) {
        processSnapshot.hidden = true;
        output.textContent = stop ? local("Сеанс завершён. Файлы песочницы сохранены.",
          "Session ended. Sandbox files were kept.") : result.native?.status === "confirmed"
          ? local("Сеанс перезапущен в той же песочнице.", "Session restarted in the same sandbox.")
          : local("Запрос на перезапуск передан. Новый процесс пока не подтверждён.",
            "Restart requested. The new process is not yet confirmed.");
      } else {
        sessionMessage.textContent = regionalHappStatus(result.network);
      }
      await refresh(true);
    } catch (error) {
      const messages = {
        native_happ_session_missing: local("Сеанс уже завершён.", "The session has ended."),
        native_happ_session_busy: local("Дождитесь окончания операции с этим сеансом.", "Wait for the current session operation."),
        native_happ_exit_unconfirmed: local("Перезапуск остановлен. Разрешённый выходной IP не подтверждён.",
          "Restart stopped. The allowed exit IP was not verified."),
        native_happ_stop_unconfirmed: local("Sandboxie не подтвердила завершение всех процессов. Прокси сеанса остановлен.",
          "Sandboxie did not confirm that all processes exited. The session proxy is paused."),
        native_happ_policy_unverified: local("Настройки песочницы изменились, действие остановлено.",
          "Sandbox settings changed. The action was stopped."),
      };
      sessionMessage.textContent = messages[error.message] || error.message;
    } finally {
      delete row.dataset.busy;
      updateRegionalHappSessions();
    }
  });
  const processSummary = processSnapshot.querySelector("[data-process-summary]");
  const processList = processSnapshot.querySelector("[data-process-list]");
  native.elements.box.addEventListener("input", () => { processSnapshot.hidden = true; });
  form.querySelector("#regional-sandbox-processes").addEventListener("click", () => inspectSandbox(native.elements.box.value.trim()));
  async function inspectSandbox(box) {
    if (pending) return;
    const unlock = lockControls();
    processSnapshot.hidden = false;
    processList.replaceChildren();
    processSummary.textContent = local("Запрашиваем процессы Sandboxie…", "Checking Sandboxie processes…");
    try {
      const snapshot = await profileAction({action:"sandbox_processes", box});
      if (!form.isConnected) return;
      const checkedAt = new Date(snapshot.checkedAt).toLocaleTimeString();
      const count = snapshot.processes.length;
      const network = snapshot.network ? `Happ · ${regionalHappStatus(snapshot.network)}` : "";
      processSummary.textContent = count
        ? `${snapshot.box} · ${local("Процессов на момент проверки", "Processes at check time")} ${count} · ${checkedAt}`
        : `${snapshot.box} · ${local("Запущенных процессов нет", "No running processes")} · ${checkedAt}`;
      if (network) processSummary.textContent += ` · ${network}`;
      for (const process of snapshot.processes) {
        const row = document.createElement("li");
        const identity = document.createElement("strong");
        identity.textContent = `${process.name || local("Имя недоступно", "Image unavailable")} · PID ${process.pid}`;
        row.append(identity);
        if (process.observedLaunch) {
          const note = document.createElement("span");
          note.textContent = local("Найден после запуска из Karnize", "Observed after launch from Karnize");
          row.append(note);
        }
        processList.append(row);
      }
    } catch (error) {
      processSummary.textContent = error.message;
    } finally { unlock(); }
  }

  async function nativeControl(action) {
    if (pending) return;
    const unlock = lockControls();
    try {
      const result = await profileAction({action});
      if (!form.isConnected) return;
      if (action === "pick_exe" && result.path && result.path !== native.elements.exe.value) chooseApplicationPath(result.path);
      if (action === "sandbox_list") {
        form.querySelector("#regional-boxes").replaceChildren(...result.boxes.map(box => new Option(box)));
        if (!result.boxes.some(box => box.toLowerCase() === native.elements.box.value.trim().toLowerCase())) {
          output.textContent = local("Выбранная песочница отсутствует. Выберите песочницу из списка.",
            "The selected sandbox is unavailable. Choose a sandbox from the list.");
          return;
        }
        output.textContent = result.boxes.length
          ? local("Список песочниц обновлён.", "Sandbox list refreshed.")
          : local("Песочницы не найдены.", "No sandboxes found.");
      }
    } catch (error) { output.textContent = error.message; }
    finally { unlock(); }
  }
  form.querySelector("#regional-browse").addEventListener("click",()=>nativeControl("pick_exe"));
  form.querySelector("#regional-list-boxes").addEventListener("click",()=>nativeControl("sandbox_list"));
  function locationChanged() {
    const preset = regionPresets[fields.preset.value];
    if (fields.location.checked && preset && !fields.latitude.value && !fields.longitude.value) {
      fields.latitude.value = preset[2];
      fields.longitude.value = preset[3];
    }
    for (const field of [fields.latitude, fields.longitude]) {
      field.disabled = !fields.location.checked;
    }
  }
  function apply(profile) {
    fields.locale.value = profile.locale;
    fields.timezone.value = profile.timezone;
    fields.location.checked = Boolean(profile.location);
    fields.latitude.value = profile.location?.latitude ?? "";
    fields.longitude.value = profile.location?.longitude ?? "";
    locationChanged();
    fields.preset.value = Object.keys(regionPresets).find(name => {
      const [locale, timezone, lat, lng] = regionPresets[name];
      return profile.locale === locale && profile.timezone === timezone &&
        (!profile.location || (profile.location.latitude === lat && profile.location.longitude === lng));
    }) || "";
  }
  picker.addEventListener("change", () => manage({action:"select", id:picker.value}));
  name.addEventListener("input", changes);
  recover.addEventListener("click", () => manage({action:"recover"}));
  reload.addEventListener("click", () => loadData(true));
  restoreDraft.addEventListener("click", async () => {
    if (pending || !deletedDrafts.length) return;
    const id = deletedDrafts[0];
    const draft = regionalDrafts.get(id);
    if (!draft) return;
    if (draft.profile.location && !Object.values(draft.profile.location).every(Number.isFinite)) {
      output.textContent = local("В черновике не заполнены координаты. Восстановите профиль без геолокации?",
        "The draft has incomplete coordinates. Restore it without geolocation?");
      if (!confirm(output.textContent)) return;
    }
    const title = prompt(local("Имя нового профиля для черновика", "New profile name for the draft"), draft.name);
    if (!title?.trim()) return;
    const profile = {...draft.profile};
    if (profile.location && !Object.values(profile.location).every(Number.isFinite)) profile.location = null;
    const unlock = lockControls();
    try {
      const data = await profileAction({action:"create", name:title, profile});
      regionalDrafts.delete(id);
      if (form.isConnected) accept(data);
    } catch (error) { output.textContent = error.message; }
    finally { unlock(); }
  });
  form.querySelector('[data-profile="duplicate"]').addEventListener("click", () => {
    const title = prompt(local("Имя копии настроек", "Name of the settings copy"));
    if (title?.trim()) manage({action:"duplicate", name:title, profile:baseline.profile});
  });
  discard.addEventListener("click", () => {
    name.value = baseline.name;
    apply(baseline.profile);
    changes();
  });
  form.querySelector('[data-profile="create"]').addEventListener("click", () => {
    const title = prompt(local("Имя нового профиля", "New profile name"));
    if (title?.trim()) manage({action:"create", name:title, profile:{locale:"en-CA", timezone:"America/Vancouver", location:null}});
  });
  form.querySelector('[data-profile="remove"]').addEventListener("click", () => {
    if (confirm(local("Убрать профиль из списка? Данные Edge останутся на диске.",
      "Remove this profile from the list? Edge data will remain on disk."))) manage({action:"remove", id:active});
  });
  form.querySelector('[data-profile="export"]').addEventListener("click", async () => {
    let saved = baseline;
    if (regionalDrafts.has(active)) {
      const choice = await chooseExport();
      if (!form.isConnected) return;
      if (choice === "draft" || choice === "save") {
        saved = { name:name.value, profile:values() };
        if (!saved.name.trim() || !saved.profile.locale || !saved.profile.timezone ||
            (saved.profile.location && !Object.values(saved.profile.location).every(Number.isFinite)) ||
            !fields.latitude.checkValidity() || !fields.longitude.checkValidity()) {
          output.textContent = local("Проверьте имя и региональные поля.", "Check profile name and regional fields.");
          return;
        }
        const unlock = lockControls();
        try {
          if (choice === "draft") {
            saved = await profileAction({action:"validate_export", name:saved.name, profile:saved.profile});
            if (!form.isConnected) return;
          } else {
            const result = await profileAction({action:"save",id:active,name:saved.name,profile:saved.profile});
            if (!form.isConnected) return;
            regionalDrafts.delete(active);
            accept(result);
            saved = baseline;
            output.textContent = local("Регион сохранён.", "Region saved.");
          }
        } catch (error) {
          output.textContent = error.message;
          return;
        } finally { unlock(); }
      } else if (choice !== "saved") return;
    }
    const blob = new Blob([JSON.stringify({version:1, name:saved.name, settings:saved.profile}, null, 2)], {type:"application/json"});
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "karnize-region.json";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  });
  form.querySelector("#regional-import").addEventListener("change", async (event) => {
    const file = event.target.files[0];
    event.target.value = "";
    if (!file) return;
    try {
      if (file.size > 8192) throw new Error(local("Файл слишком большой.", "Profile file is too large."));
      const data = JSON.parse(await file.text());
      if (data.version !== undefined && data.version !== 1) throw new Error(local("Неизвестная версия профиля.", "Unsupported profile version."));
      await manage({action:"import", name:data.name, profile:data.settings});
    } catch(error) { output.textContent = error.message; }
  });
  form.addEventListener("change", (event) => {
    if (event.target === fields.location) { locationChanged(); changes(); }
    if (event.target !== fields.preset) return;
    const preset = regionPresets[fields.preset.value];
    if (preset) {
      const [locale, timezone, latitude, longitude] = preset;
      apply({ locale, timezone, location: fields.location.checked ? { latitude, longitude } : null });
      fields.latitude.value = latitude;
      fields.longitude.value = longitude;
      changes();
    }
  });
  web.addEventListener("input", (event) => {
    if (["locale", "timezone", "latitude", "longitude"].includes(event.target.name)) {
      fields.preset.value = "";
      changes();
    }
  });
  fields.url.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.isComposing) {
      event.preventDefault();
      web.requestSubmit(web.querySelector('[value="web"]'));
    }
  });
  form.addEventListener("submit", async (event) => {
    if (event.target !== web && event.target !== native) return;
    event.preventDefault();
    const action = event.submitter?.value;
    if (!action || pending) return;
    const payload = { action };
    if (action === "native_happ") {
      payload.target = native.elements.exe.value.trim();
      payload.expected_exit = native.elements.native_expected_exit.value.trim();
      payload.blocked_ips = native.elements.native_blocked_ips.value.trim();
      if (!payload.target || !payload.expected_exit) {
        output.textContent = local("Для запуска через Happ укажите EXE и разрешённый выходной IP.",
          "Enter an EXE and an allowed exit IP to launch through Happ.");
        return;
      }
    } else if (action === "native" || action === "native_offline") {
      if (action === "native" && !native.elements.windows_network.checked) {
        output.textContent = local("Запуск остановлен. Защищённый маршрут для EXE недоступен.",
          "Launch blocked. A protected EXE route is unavailable.");
        return;
      }
      if (action === "native_offline") {
        payload.action = "native";
        payload.offline = true;
      } else {
        payload.use_windows_network = true;
      }
      native.elements.windows_network.checked = false;
      payload.target = native.elements.exe.value;
      payload.box = native.elements.box.value;
    } else {
      if (action === "web") {
        payload.target = fields.url.value;
        const expected = fields.expected_exit.value.trim();
        if (expected) payload.expected_exit = expected;
        const blocked = fields.blocked_ips.value.trim();
        if (blocked) {
          if (!expected) {
            output.textContent = local("Для фильтрации укажите разрешённый выходной IP.",
              "Enter an allowed exit IP to filter destinations.");
            return;
          }
          payload.blocked_ips = blocked;
        }
        if (!payload.target.trim()) {
          output.textContent = local("Введите адрес сайта.", "Enter a website URL.");
          return;
        }
      }
      const location = fields.location.checked ? {
        latitude: fields.latitude.valueAsNumber, longitude: fields.longitude.valueAsNumber,
      } : null;
      if (location && !Object.values(location).every(Number.isFinite)) {
        output.textContent = local("Введите обе координаты.", "Enter both coordinates.");
        return;
      }
      if (active) payload.id = active;
      if (action === "save" && active) payload.name = name.value;
      payload.profile = { locale: fields.locale.value.trim(), timezone: fields.timezone.value.trim(), location };
    }
    const unlock = lockControls();
    output.textContent = local("Выполняется…", "Working…");
    try {
      const result = await profileAction(payload);
      if (!form.isConnected) return;
      if (action === "save") {
        regionalDrafts.delete(active);
        accept(result.profile ? result : {profile:payload.profile});
        output.textContent = local("Регион сохранён.", "Region saved.");
      } else if (result.observed) {
        const observed = `${local("Проверено в браузере", "Observed in browser")} · ${result.observed.locale} · ${result.observed.timezone}`;
        output.textContent = result.httpStatus >= 400
          ? `${local("Ошибка загрузки страницы", "Page returned an error")} · HTTP ${result.httpStatus}. ${observed}`
          : [0, 204, 205].includes(result.httpStatus)
            ? `${local("Страница без содержимого", "Page did not return content")}. ${observed}` : observed;
      } else if (result.happSandbox) {
        const created = result.native.box;
        if (!appPicker.value) native.elements.box.value = created;
        form.querySelector("#regional-process-snapshot").hidden = true;
        const details = result.native.status === "confirmed" ? ` · PID ${result.native.pid}` :
          ` · ${local("процесс пока не подтверждён", "process not yet confirmed")}`;
        output.textContent = `${local("Создана отдельная песочница Happ", "Dedicated Happ sandbox created")} · ${created}${details}`;
      } else if (result.native?.status === "confirmed") {
        output.textContent = `${local("Новый процесс найден в песочнице", "New process found in sandbox")} · ${result.native.box} · PID ${result.native.pid}`;
      } else {
        const reasons = {
          initial_snapshot_unavailable: local("Список процессов до запуска недоступен.", "The process list before launch was unavailable."),
          followup_snapshot_unavailable: local("Список процессов после запуска недоступен.", "The process list after launch was unavailable."),
          multiple_matching_processes: local("Найдено несколько подходящих процессов.", "Multiple matching processes were found."),
          new_process_not_observed: local("Новый процесс не появился за время проверки.", "No new process appeared within the confirmation window."),
        };
        const reason = reasons[result.native?.confirmationIssue];
        output.textContent = [local("Sandboxie приняла запрос на запуск. Изоляция не подтверждена.", "Sandboxie accepted the launch request. Isolation remains unverified."),
          reason, reason && local("Проверьте процессы песочницы перед повторным запуском.", "Check sandbox processes before trying again.")].filter(Boolean).join(" ");
      }
    } catch (error) {
      if (action === "native_happ") {
        const errors = {
          native_happ_features_unavailable: local("Нужны активная фильтрация WFP и функция SOCKS5 в Sandboxie Plus.",
            "Sandboxie Plus WFP and SOCKS5 interception must be available."),
          native_happ_socks_required: local("Укажите прокси Happ SOCKS5 в настройках.", "Configure a Happ SOCKS5 endpoint in Settings."),
          native_happ_policy_unverified: local("Не удалось подтвердить ограничения песочницы. Запуск остановлен.",
            "Sandbox restrictions could not be verified. Launch stopped."),
          native_happ_session_limit: local("Открыто восемь песочниц Happ. Закройте одну из них.", "Eight Happ sandboxes are active. Close one first."),
        };
        output.textContent = errors[error.message] || error.message;
        return;
      }
      output.textContent = action === "native_offline"
        ? (["sandbox_wfp_unavailable", "sandbox_offline_unverified"].includes(error.message) ? setupError(error) : error.message)
        : error.message;
    } finally {
      unlock();
    }
  });
  async function loadData(restore) {
    if (pending) return;
    const unlock = lockControls();
    let loaded = false;
    let damaged = false;
    try {
      const response = await fetch("/api/region");
      if (!response.ok) throw new Error(response.statusText);
      const data = await response.json();
      if (!form.isConnected) return;
      if (data.error) {
        restoreDraft.hidden = true;
        damaged = true;
        manager.hidden = true;
        recover.hidden = false;
        output.textContent = data.error;
        return;
      }
      accept(data, restore);
      loaded = true;
    } catch (error) {
      output.textContent = error.message;
      reload.hidden = false;
    } finally {
      unlock();
      if (loaded || damaged) webBox.disabled = damaged;
      boxes[1].disabled = false;
    }
  }
  await loadData(true);
  if (!form.isConnected || pending) return;
  await updateApplications("applications");
}

window.addEventListener("beforeunload", event => {
  if (!regionalDrafts.size) return;
  event.preventDefault();
  event.returnValue = "";
});
