import assert from 'node:assert/strict';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

test('Apps form and application rows fit narrow Windows layouts in Russian and English', async () => {
  const browser = await chromium.launch({
    executablePath: process.env.KARNIZE_TEST_CHROMIUM, channel: process.env.KARNIZE_TEST_CHANNEL,
  });
  try {
    for (const [lang, width, deviceScaleFactor] of [['ru', 360, 1.5], ['en', 360, 1.5], ['ru', 731, 1.75], ['en', 731, 1.75]]) {
      const page = await browser.newPage({ viewport: { width, height: 480 }, deviceScaleFactor });
      await page.route('http://localhost:3111/**', route => {
        const path = new URL(route.request().url()).pathname;
        if (path === '/api/state') return route.fulfill({ json: { lang, goos: 'windows', status: 'ok', settings: {},
          apps: [{ id: 'test', name: 'Application'.repeat(12), custom: true, enabled: true, running: false, match: ['long-executable-name'.repeat(10)] }],
        } });
        if (path === '/api/countries') return route.fulfill({ json: [] });
        return route.fulfill({ path: fileURLToPath(new URL('../internal/ui/panel' +
          (path === '/' ? '/index.html' : path), import.meta.url)) });
      });
      await page.goto('http://localhost:3111/#apps');
      await page.locator('#cAdd').waitFor();
      const dimensions = await page.locator('main').evaluate(main => [main.scrollWidth, main.clientWidth]);
      assert.equal(dimensions[0], dimensions[1], `${lang}, ${width}px`);
      assert.ok(await page.locator('#cName').getAttribute('aria-label'));
      await page.close();
    }
  } finally { await browser.close(); }
});

test('regional form keeps edits and routes keyboard actions during state polling', async () => {
  const executablePath = process.env.KARNIZE_TEST_CHROMIUM;
  const channel = process.env.KARNIZE_TEST_CHANNEL;
  const browser = await chromium.launch({ executablePath, channel, headless: true });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(5000);
    const posts = [];
    let status = 'ok';
    await page.route('http://localhost:3111/**', route => {
      const path = new URL(route.request().url()).pathname;
      switch (path) {
        case '/api/state':
          return route.fulfill({ json: { lang: 'ru', goos: 'windows', status, version: 'test',
            settings: { happ_proxy: 'http://127.0.0.1:8080' } } });
        case '/api/countries':
          return route.fulfill({ json: [] });
        case '/api/region':
          if (route.request().method() === 'POST') {
            const request = route.request().postDataJSON();
            if (request.action === 'applications') return route.fulfill({ json: { applications: [] } });
            posts.push(request);
            return route.fulfill({ json: posts.at(-1).action === 'web' ?
              { observed: { locale: 'fr-CA', timezone: 'Europe/Berlin' } } : {} });
          }
          return route.fulfill({ json: { profile: { locale: 'en-CA', timezone: 'America/Vancouver', location: null } } });
        default:
          return route.fulfill({ path: fileURLToPath(new URL('../internal/ui/panel' +
            (path === '/' ? '/index.html' : path), import.meta.url)) });
      }
    });
    await page.goto('http://localhost:3111/#regional');
    const locale = page.locator('[name=locale]');
    const preset = page.locator('[name=preset]');
    await page.waitForSelector('[name=locale]:enabled');
    assert.equal(await preset.inputValue(), 'Canada');
    await page.locator('[name=location]').check();
    assert.equal(await page.locator('[name=latitude]').inputValue(), '49.2827');
    await page.locator('[name=location]').uncheck();
    await preset.selectOption('Germany');
    await locale.fill('fr-CA');
    assert.equal(await preset.inputValue(), '');
    status = 'frozen';
    await page.waitForSelector('.badge.frozen');
    assert.equal(await locale.inputValue(), 'fr-CA');
    assert.equal(await locale.evaluate(el => el === document.activeElement), true);
    await page.getByText('Есть несохранённые изменения.').waitFor();
    await page.evaluate(() => { location.hash = 'settings'; });
    await page.waitForURL('**/#settings');
    await page.evaluate(() => { location.hash = 'regional'; });
    await page.waitForSelector('[name=locale]:enabled');
    assert.equal(await locale.inputValue(),'fr-CA');
    const url = page.locator('[name=url]');
    await url.fill('https://example.test/?private=1');
    await locale.press('Enter');
    await page.getByText('Регион сохранён.').waitFor();
    assert.equal(posts.at(-1).action, 'save');
    assert.equal('target' in posts.at(-1), false);
    await page.locator('[name=blocked_ips]').fill('8.8.4.4, 2001:4860::/32');
    await url.press('Enter');
    await page.getByText('Для фильтрации укажите разрешённый выходной IP.').waitFor();
    await page.locator('[name=expected_exit]').fill('8.8.8.8');
    await url.press('Enter');
    await page.getByText('Проверено в браузере', { exact: false }).waitFor();
    assert.equal(posts.at(-1).expected_exit, '8.8.8.8');
    assert.equal(posts.at(-1).blocked_ips, '8.8.4.4, 2001:4860::/32');
    assert.deepEqual([posts.at(-1).action, posts.at(-1).target], ['web', 'https://example.test/?private=1']);
    const exe = page.locator('[name=exe]');
    await exe.fill('C:\\Apps\\Demo.exe');
    await exe.press('Enter');
    await page.getByText('Запуск остановлен.', { exact:false }).waitFor();
    assert.equal(posts.some(post => post.action === 'native'), false);
    await page.locator('[name=windows_network]').check();
    await exe.press('Enter');
    await page.getByText('Sandboxie приняла запрос на запуск.', {exact:false}).waitFor();
    assert.deepEqual(posts.at(-1), { action: 'native', target: 'C:\\Apps\\Demo.exe', box: 'Karnize', use_windows_network: true });
    await page.locator('[value=native_offline]').click();
    await page.getByText('Sandboxie приняла запрос на запуск.', {exact:false}).waitFor();
    assert.deepEqual(posts.at(-1), { action: 'native', target: 'C:\\Apps\\Demo.exe', box: 'Karnize', offline: true });
  } finally {
    await browser.close();
  }
});

test('profile switching isolates launch fields and locks edits until a save completes', { timeout:15000 }, async () => {
  const b = await chromium.launch({executablePath:process.env.KARNIZE_TEST_CHROMIUM,channel:process.env.KARNIZE_TEST_CHANNEL});
  try {
    const page = await b.newPage();
    const settings = {locale:'en-CA',timezone:'America/Vancouver',location:null};
    const items = ['A','B'].map(id=>({id,name:id,settings}));
    let active='A', revision=1, saving, damaged=false;
    await page.route('http://localhost:3111/**',async route=>{
      const path=new URL(route.request().url()).pathname;
      if(path==='/api/state') return route.fulfill({json:{lang:'ru',goos:'windows',status:'ok',
        settings:{happ_proxy:'http://127.0.0.1:8080'}}});
      if(path==='/api/countries') return route.fulfill({json:[]});
      if(path==='/api/region') {
        if(damaged) return route.fulfill({json:{error:'damaged'}});
        if(route.request().method()==='POST') {
          const body=route.request().postDataJSON();
          if (body.action === 'applications') return route.fulfill({json:{applications:[]}});
          assert.equal(body.revision,String(revision));
          revision++;
          if(body.action==='select') active=body.id;
          if(body.action==='save') await new Promise(resolve=>{saving=resolve});
        }
        return route.fulfill({json:{profile:settings,profiles:{active,items,revision:String(revision)}}});
      }
      return route.fulfill({path:fileURLToPath(new URL('../internal/ui/panel'+(path==='/'?'/index.html':path),import.meta.url))});
    });
    await page.goto('http://localhost:3111/#regional');
    await page.locator('[name=url]').fill('https://example.test/?private=A');
    await page.locator('[name=exe]').fill('C:\\Demo.exe');
    await page.locator('#regional-active').selectOption('B');
    await page.waitForFunction(()=>document.querySelector('#regional-name').value==='B');
    assert.equal(await page.locator('[name=url]').inputValue(),'');
    assert.equal(await page.locator('[name=exe]').inputValue(),'');
    await page.locator('[value=save]').click();
    assert.equal(await page.locator('#regional-name').isDisabled(),true);
    assert.equal(await page.locator('#regional-active').isDisabled(),true);
    while (!saving) await new Promise(resolve=>setTimeout(resolve,10));
    saving();
    await page.getByText('Регион сохранён.').waitFor();
    await page.locator('#regional-web summary').click();
    await page.locator('.regional-map').press('ArrowUp');
    assert.equal(await page.locator('[name=latitude]').inputValue(),'1.00000');
    damaged=true;
    page.on('dialog',dialog=>dialog.accept());
    await page.reload();
    await page.getByText('damaged',{exact:true}).waitFor();
    assert.equal(await page.locator('[value=web]').isDisabled(),true);
    assert.equal(await page.locator('#regional-recover').isVisible(),true);
  } finally {await b.close()}
});

test('rebases independent edits and keeps launch choices explicit', { timeout: 20000 }, async () => {
  const b = await chromium.launch({ executablePath: process.env.KARNIZE_TEST_CHROMIUM, channel: process.env.KARNIZE_TEST_CHANNEL });
  try {
    const page = await b.newPage({ viewport: { width: 360, height: 740 } });
    page.setDefaultTimeout(4000);
    let revision = 1;
    let profile = { locale: 'en-CA', timezone: 'America/Vancouver', location: null };
    let release;
    let delaySave = false;
    let happSessions = [];
    let proxySearches = 0;
    const applications = [
      { id: 'demo', name: 'Demo', path: 'C:\\Apps\\Demo.exe', box: 'DemoBox', expectedExit: '8.8.8.8', blockedIPs: '1.1.1.0/24' },
      { id: 'other', name: 'Other', path: 'C:\\Apps\\Other.exe', box: 'OtherBox' },
    ];
    const registry = () => ({ profile, profiles: { active: 'A', revision: String(revision),
      items: [{ id: 'A', name: 'Default', settings: profile }] } });
    await page.route('http://localhost:3111/**', async route => {
      const path = new URL(route.request().url()).pathname;
      if (path === '/api/state') return route.fulfill({ json: { lang: 'en', goos: 'windows',
        status: 'ok', settings: {}, regionalHappSessions: happSessions } });
      if (path === '/api/countries') return route.fulfill({ json: [] });
      if (path === '/api/region') {
        if (route.request().method() === 'GET') return route.fulfill({ json: registry() });
        const body = route.request().postDataJSON();
        if (body.action === 'applications') return route.fulfill({ json: { applications } });
        if (body.action === 'application_update') {
          assert.equal(body.id, 'other');
          assert.equal(body.expected_exit, '9.9.9.9');
          assert.equal(body.blocked_ips, '');
          applications[1].expectedExit = body.expected_exit;
          return route.fulfill({ json: { applications } });
        }
        if (body.action === 'sandbox_list') return route.fulfill({ json: { boxes: ['OtherBox'] } });
        if (body.action === 'native_happ') {
          assert.equal(body.target, 'C:\\Apps\\Demo.exe');
          assert.equal(body.expected_exit, '8.8.8.8');
          assert.equal(body.blocked_ips, '1.1.1.0/24');
          assert.equal('box' in body, false);
          happSessions = [
            { box: 'KarnizeH_123', app: 'Demo.exe', pid: 1234, expectedIp: '8.8.8.8', status: 'allowed' },
            { box: 'KarnizeH_456', app: 'Other.exe', pid: 4567, expectedIp: '8.8.8.8', status: 'allowed' },
          ];
          return route.fulfill({ json: { happSandbox: true, native: { box: 'KarnizeH_123', pid: 1234, status: 'confirmed' } } });
        }
        if (body.action === 'native_happ_stop' || body.action === 'native_happ_restart') {
          assert.equal(body.box, 'KarnizeH_123');
          if (body.action === 'native_happ_stop') {
            happSessions = happSessions.filter(session => session.box !== body.box);
            return route.fulfill({ json: { native: { box: body.box, status: 'stopped' } } });
          }
          happSessions.find(session => session.box === body.box).pid = 2222;
          return route.fulfill({ json: { native: { box: body.box, status: 'confirmed', pid: 2222 } } });
        }
        if (body.action === 'native_happ_pause' || body.action === 'native_happ_resume') {
          assert.equal(body.box, 'KarnizeH_123');
          const network = body.action === 'native_happ_pause' ? 'paused' : 'allowed';
          happSessions[0].status = network;
          return route.fulfill({ json: { network } });
        }
        if (body.action === 'sandbox_processes') {
          assert.equal(body.box, 'Karnize_NL');
          return route.fulfill({ json: { box: body.box, checkedAt: '2026-01-02T03:04:05Z', processes: [
            { pid: 1234, name: 'browser.exe', observedLaunch: true },
            { pid: 4567, observedLaunch: false },
          ] } });
        }
        if (body.action === 'setup_status') {
          return route.fulfill({ json: { proxy: 'socks5://127.0.0.1:10808', setup: {
            sandboxieFound: true, sandboxieService: 'running', sandboxieCanCreate: true, sandboxieWFP: true, sandboxieBoxes: ['OtherBox'],
            windowsFiltering: 'running', sandboxieWFPReported: true, sandboxieProxyReported: true, sandboxieInterception: false,
            nodeAvailable: true, browserFiles: true,
          } } });
        }
        if (body.action === 'setup_create_sandbox') {
          if (body.box === 'OtherBox') return route.fulfill({ status: 409, json: { error: 'sandbox_name_exists' } });
          assert.equal(body.box, 'Karnize_NL');
          assert.equal(body.offline, true);
          return route.fulfill({ json: { box: body.box } });
        }
        if (body.action === 'setup_discover_happ') {
          if (proxySearches++ === 0) {
            return route.fulfill({ json: { candidates: [], processDetected: true, loopbackDetected: false } });
          }
          return route.fulfill({ json: { candidates: [{ endpoint: 'socks5://[::1]:10819', process: 'Happ.exe' }] } });
        }
        if (['setup_probe', 'setup_apply'].includes(body.action)) {
          assert.equal(body.proxy, 'socks5://[::1]:10819');
          assert.equal(body.previous_proxy, 'socks5://127.0.0.1:10808');
          if (body.action === 'setup_apply') {
            assert.equal(body.expected_exit, '8.8.8.8');
            assert.equal(body.discovered_proxy, true);
          }
          return route.fulfill({ json: { proxy: body.proxy, ip: '8.8.8.8' } });
        }
        if (body.action === 'validate_export') {
          return route.fulfill({ status: 400, json: { error: 'Invalid time zone' } });
        }
        if (body.revision !== String(revision)) {
          return route.fulfill({ status: 409, json: { error: 'Conflict' } });
        }
        if (delaySave) await new Promise(resolve => { release = resolve; });
        profile = body.profile;
        revision++;
        return route.fulfill({ json: registry() });
      }
      return route.fulfill({ path: fileURLToPath(new URL('../internal/ui/panel' +
        (path === '/' ? '/index.html' : path), import.meta.url)) });
    });
    await page.goto('http://localhost:3111/#regional');
    const locate = selector => page.locator(selector);
    await locate('[name=locale]:enabled').waitFor();
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 360);

    await locate('#regional-applications').selectOption('demo');
    assert.equal(await locate('[name=native_blocked_ips]').inputValue(), '1.1.1.0/24');
    await locate('#regional-applications').selectOption('other');
    assert.equal(await locate('[name=native_expected_exit]').inputValue(), '');
    assert.equal(await locate('[name=native_blocked_ips]').inputValue(), '');
    await locate('.regional-happ-native summary').click();
    await locate('[name=native_expected_exit]').fill('9.9.9.9');
    const savedAppResponse = page.waitForResponse(response => response.request().postDataJSON()?.action === 'application_update');
    await locate('#regional-add-app').click();
    assert.equal((await savedAppResponse).ok(), true);
    await locate('#regional-applications').selectOption('demo');
    assert.equal(await locate('[name=native_expected_exit]').inputValue(), '8.8.8.8');
    await locate('#regional-applications').selectOption('other');
    assert.equal(await locate('[name=native_expected_exit]').inputValue(), '9.9.9.9');
    await locate('#regional-applications').selectOption('');
    await locate('.regional-happ-native summary').click();

    await locate('[name=locale]').fill('fr-CA');
    profile = { ...profile, timezone: 'America/Toronto' };
    revision++;
    await locate('[value=save]').click();
    await locate('#regional-reload').click();
    await page.waitForFunction(() => document.querySelector('[name=timezone]').value === 'America/Toronto');
    assert.equal(await locate('[name=locale]').inputValue(), 'fr-CA');

    await locate('#regional-list-boxes').click();
    await page.getByText('The selected sandbox is unavailable.', { exact: false }).waitFor();
    assert.equal(await locate('[name=box]').inputValue(), 'Karnize');

    await locate('[name=timezone]').fill('No/SuchZone');
    let downloaded = false;
    page.on('download', () => { downloaded = true; });
    await locate('[data-profile=export]').click();
    await page.getByRole('button', { name: 'Export draft', exact: true }).click();
    await page.getByText('Invalid time zone').waitFor();
    assert.equal(downloaded, false);

    await locate('[name=timezone]').fill('America/Toronto');
    await locate('#regional-web summary').click();
    await locate('#regional-city').fill('Торонто');
    await locate('#regional-city').press('Tab');
    assert.equal(await locate('[name=latitude]').inputValue(), '43.6532');
    await page.getByRole('button', { name: 'Zoom in' }).click();
    assert.equal(await locate('#regional-map-zoom').inputValue(), '1.5');
    await locate('[data-map-pan]').check();
    await locate('.regional-map').press('ArrowRight');
    assert.equal(await locate('[name=longitude]').inputValue(), '-79.3832');
    await locate('[data-map-center]').click();
    await locate('[data-map-reset]').click();
    assert.equal(await locate('#regional-map-zoom').inputValue(), '1');
    assert.equal(await locate('[data-map-pan]').isChecked(), false);
    delaySave = true;
    await locate('[value=save]').click();
    try {
      const map = locate('.regional-map');
      await map.scrollIntoViewIfNeeded();
      const bounds = await map.boundingBox();
      await page.mouse.click(bounds.x + bounds.width / 2, bounds.y + bounds.height / 2);
      assert.equal(await locate('[name=latitude]').inputValue(), '43.6532');
    } finally {
      release?.();
    }
    await page.getByText('Region saved.').waitFor();
    assert.equal(profile.location.latitude, 43.6532);

    await locate('#regional-open-setup').click();
    await page.getByText('Sandboxie service · running', { exact: true }).waitFor();
    assert.equal(await locate('[data-setup-apply]').isDisabled(), true);
    await page.getByText('Windows filtering service (BFE) · running', { exact: true }).waitFor();
    await page.getByText('Sandboxie SOCKS5 interception · driver did not confirm the certificate', { exact: true }).waitFor();
    await locate('[data-setup-discover]').click();
    await page.getByText('A Happ process was found. No associated local TCP listener was detected.', { exact: false }).waitFor();
    assert.equal(await locate('[data-setup-apply]').isDisabled(), true);
    await locate('[data-setup-discover]').click();
    await page.getByText('Choose a detected endpoint, then verify its exit IP.', { exact: true }).waitFor();
    assert.equal(await locate('[data-setup-proxy]').inputValue(), 'socks5://127.0.0.1:10808');
    await locate('[data-setup-candidate-use]').click();
    assert.equal(await locate('[data-setup-proxy]').inputValue(), 'socks5://[::1]:10819');
    assert.equal(await locate('[data-setup-apply]').isDisabled(), true);
    await locate('[data-setup-probe]').click();
    await page.getByText('Exit IP verified · 8.8.8.8', { exact: true }).waitFor();
    assert.equal(await locate('[data-setup-exit]').isDisabled(), true);
    await locate('[data-setup-apply]').click();
    await page.getByText('Proxy saved · 8.8.8.8', { exact: true }).waitFor();
    await locate('[data-setup-exit-native]').click();
    assert.equal(await locate('[name=native_expected_exit]').inputValue(), '8.8.8.8');
    await locate('.regional-happ-native summary').click();
    await locate('#regional-open-setup').click();
    await locate('[data-setup-box-name]').fill('OtherBox');
    await locate('[data-setup-create]').click();
    await page.getByText('A sandbox or configuration section with this name already exists.', { exact: true }).waitFor();
    await locate('[data-setup-box-name]').fill('Karnize_NL');
    await locate('[data-setup-offline]').check();
    await locate('[data-setup-create]').click();
    await page.getByText('Sandbox created · Karnize_NL', { exact: true }).waitFor();
    await locate('[data-setup-select]').click();
    assert.equal(await locate('[name=box]').inputValue(), 'Karnize_NL');
    await locate('#regional-sandbox-processes').click();
    await page.getByText('browser.exe · PID 1234', { exact: true }).waitFor();
    assert.equal(await page.getByText('Observed after launch from Karnize', { exact: true }).count(), 1);
    await page.getByText('Image unavailable · PID 4567', { exact: true }).waitFor();
    await locate('[name=box]').fill('OtherBox');
    assert.equal(await locate('#regional-process-snapshot').isHidden(), true);
    assert.equal(await locate('[name=windows_network]').isChecked(), false);
    await locate('[name=exe]').fill('C:\\Apps\\Demo.exe');
    await locate('.regional-happ-native summary').click();
    await locate('[name=native_expected_exit]').fill('8.8.8.8');
    await locate('[name=native_blocked_ips]').fill('1.1.1.0/24');
    await locate('[value=native_happ]').click();
    await page.getByText('Dedicated Happ sandbox created · KarnizeH_123 · PID 1234', { exact: true }).waitFor();
    assert.equal(await locate('[name=box]').inputValue(), 'KarnizeH_123');
    const first = locate('[data-box="KarnizeH_123"]');
    const second = locate('[data-box="KarnizeH_456"]');
    await first.getByRole('button', { name: 'Pause network' }).click();
    await first.getByText('Network manually paused', { exact: true }).waitFor();
    assert.equal(await second.getByText('Network available · exit IP verified', { exact: true }).isVisible(), true);
    await first.getByRole('button', { name: 'Verify and restore network' }).click();
    await first.getByText('Network available · exit IP verified', { exact: true }).waitFor();
    await first.getByRole('button', { name: 'End session' }).click();
    const confirmDialog = page.getByRole('dialog', { name: 'Confirm session action' });
    await confirmDialog.getByRole('button', { name: 'Cancel' }).click();
    assert.equal(await first.isVisible(), true);
    await first.getByRole('button', { name: 'Restart' }).click();
    await confirmDialog.getByRole('button', { name: 'Restart' }).click();
    await page.getByText('Session restarted in the same sandbox.', { exact: true }).waitFor();
    await first.getByText('PID 2222', { exact: false }).waitFor();
    await first.getByRole('button', { name: 'End session' }).click();
    await confirmDialog.getByRole('button', { name: 'End session' }).click();
    await page.getByText('Session ended. Sandbox files were kept.', { exact: true }).waitFor();
    await first.waitFor({ state: 'detached' });
    assert.equal(await second.isVisible(), true);
  } finally { await b.close(); }
});
