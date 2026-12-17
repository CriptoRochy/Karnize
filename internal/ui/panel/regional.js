"use strict";

const regionPresets = {
  Canada: ["en-CA", "America/Vancouver", 49.2827, -123.1207],
  Germany: ["de-DE", "Europe/Berlin", 52.52, 13.405],
  Japan: ["ja-JP", "Asia/Tokyo", 35.6762, 139.6503],
  "United States": ["en-US", "America/New_York", 40.7128, -74.006],
};

function regional() {
  const local = (ru, en) => S.lang === "en" ? en : ru;
  return `<form id="regional-form" class="regional-form">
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
    <fieldset disabled>
      <legend>${local("Приложение Windows через Sandboxie", "Windows app through Sandboxie")}</legend>
      <label>EXE <input name="exe" placeholder="C:\\Apps\\App.exe"></label>
      <label>${local("Имя песочницы", "Sandbox name")} <input name="box" value="Karnize" maxlength="32"></label>
      <p>${local("Приложение получает системный регион Windows. Маршрут задаётся отдельно в Windows или Happ.", "The app uses the Windows system region. Configure its route separately in Windows or Happ.")}</p>
      <button type="submit" name="action" value="native" formnovalidate>${local("Запустить EXE", "Launch EXE")}</button>
    </fieldset>
    <output role="status"></output>
  </form>`;
}

async function loadRegionalForm() {
  const form = document.getElementById("regional-form");
  const fields = form.elements;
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
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const action = event.submitter?.value;
    if (!action) return;
    const payload = { action };
    if (action === "native") {
      payload.target = fields.exe.value;
      payload.box = fields.box.value;
    } else {
      payload.target = fields.url.value;
      const location = fields.location.checked ? {
        latitude: fields.latitude.valueAsNumber, longitude: fields.longitude.valueAsNumber,
      } : null;
      if (location && !Object.values(location).every(Number.isFinite)) {
        output.textContent = local("Введите обе координаты.", "Enter both coordinates.");
        return;
      }
      payload.profile = { locale: fields.locale.value.trim(), timezone: fields.timezone.value.trim(), location };
    }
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
      boxes.forEach(box => { box.disabled = false; });
    }
  });
  boxes[1].disabled = false;
  try {
    const response = await fetch("/api/region");
    if (!response.ok) throw new Error(response.statusText);
    const data = await response.json();
    apply(data.profile);
    if (data.error) output.textContent = data.error;
    webBox.disabled = false;
  } catch (error) {
    output.textContent = error.message;
  }
}
