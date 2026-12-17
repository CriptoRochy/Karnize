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

function regional() {
  const local = (ru, en) => S.lang === "en" ? en : ru;
  return `<section id="regional-form" class="regional-form">
    <div id="regional-network">
      <div data-regional-observation></div>
      <button class="btn" type="button" data-op="check_now">${t("check")}</button>
      <a href="#settings">${t("happ_proxy")}</a>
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
      <label>URL <input name="url" type="url" placeholder="https://example.com"></label>
      <p>${local("Трафик браузера использует прокси Happ из настроек.", "Browser traffic uses the Happ proxy from Settings.")}</p>
      <button type="submit" name="action" value="save" formnovalidate>${local("Сохранить регион", "Save region")}</button>
      <button type="submit" name="action" value="web">${local("Открыть сайт", "Open site")}</button>
    </fieldset>
    </form>
    <form id="regional-native">
    <fieldset disabled>
      <legend>${local("Приложение Windows через Sandboxie", "Windows app through Sandboxie")}</legend>
      <label>EXE <input name="exe" placeholder="C:\\Apps\\App.exe"></label>
      <label>${local("Имя песочницы", "Sandbox name")} <input name="box" value="Karnize" maxlength="32"></label>
      <p>${local("Приложение получает системный регион Windows. Маршрут задаётся отдельно в Windows или Happ.", "The app uses the Windows system region. Configure its route separately in Windows or Happ.")}</p>
      <button type="submit" name="action" value="native" formnovalidate>${local("Запустить EXE", "Launch EXE")}</button>
    </fieldset>
    </form>
    <output role="status"></output>
  </section>`;
}

function updateRegionalNetwork() {
  const panel = document.getElementById("regional-network");
  if (panel && S.settings) {
    const checkedAt = S.happ?.checkedAt ? new Date(S.happ.checkedAt).toLocaleTimeString() : "";
    const route = ["active", "starting", "stopping", "stopped"].includes(S.routerStatus)
      ? t("router_" + S.routerStatus) : "";
    panel.querySelector("[data-regional-observation]").innerHTML = happTile() +
      '<p>' + [S.settings.happ_proxy, checkedAt, route].filter(Boolean).map(esc).join(" · ") + '</p>';
  }
}

async function loadRegionalForm() {
  const form = document.getElementById("regional-form");
  const web = form.querySelector("#regional-web");
  const native = form.querySelector("#regional-native");
  const fields = web.elements;
  updateRegionalNetwork();
  let pending = false;
  const output = form.querySelector("output");
  const webBox = form.querySelector("fieldset");
  const boxes = Array.from(form.querySelectorAll("fieldset"));
  const local = (ru, en) => S.lang === "en" ? en : ru;
  function locationChanged() {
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
  form.addEventListener("change", (event) => {
    if (event.target === fields.location) locationChanged();
    if (event.target !== fields.preset) return;
    const preset = regionPresets[fields.preset.value];
    if (preset) {
      const [locale, timezone, latitude, longitude] = preset;
      apply({ locale, timezone, location: fields.location.checked ? { latitude, longitude } : null });
      fields.latitude.value = latitude;
      fields.longitude.value = longitude;
    }
  });
  web.addEventListener("input", (event) => {
    if (["locale", "timezone", "latitude", "longitude"].includes(event.target.name)) {
      fields.preset.value = "";
    }
  });
  fields.url.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.isComposing) {
      event.preventDefault();
      web.requestSubmit(web.querySelector('[value="web"]'));
    }
  });
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const action = event.submitter?.value;
    if (!action || pending) return;
    const payload = { action };
    if (action === "native") {
      payload.target = native.elements.exe.value;
      payload.box = native.elements.box.value;
    } else {
      if (action === "web") {
        payload.target = fields.url.value;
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
      payload.profile = { locale: fields.locale.value.trim(), timezone: fields.timezone.value.trim(), location };
    }
    pending = true;
    const disabled = boxes.map(box => box.disabled);
    boxes.forEach(box => { box.disabled = true; });
    output.textContent = local("Выполняется…", "Working…");
    try {
      const response = await fetch("/api/region", {
        method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(payload),
      });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error || response.statusText);
      output.textContent = result.observed
        ? `${local("Проверено в браузере", "Observed in browser")} · ${result.observed.locale} · ${result.observed.timezone}`
        : action === "save" ? local("Регион сохранён.", "Region saved.")
        : local("Sandboxie приняла запрос на запуск.", "Sandboxie accepted the launch request.");
    } catch (error) {
      output.textContent = error.message;
    } finally {
      pending = false;
      boxes.forEach((box, index) => { box.disabled = disabled[index]; });
    }
  });
  try {
    const response = await fetch("/api/region");
    if (!response.ok) throw new Error(response.statusText);
    const data = await response.json();
    apply(data.profile);
    if (data.error) output.textContent = data.error;
    webBox.disabled = false;
  } catch (error) {
    output.textContent = error.message;
  } finally {
    boxes[1].disabled = false;
  }
}
