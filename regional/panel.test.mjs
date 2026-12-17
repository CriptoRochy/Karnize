import assert from 'node:assert/strict';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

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
            posts.push(route.request().postDataJSON());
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
    await url.press('Enter');
    await page.getByText('Проверено в браузере', { exact: false }).waitFor();
    assert.deepEqual([posts.at(-1).action, posts.at(-1).target], ['web', 'https://example.test/?private=1']);
    const exe = page.locator('[name=exe]');
    await exe.fill('C:\\Apps\\Demo.exe');
    await exe.press('Enter');
    await page.getByText('Sandboxie приняла запрос на запуск.', {exact:false}).waitFor();
    assert.deepEqual(posts.at(-1), { action: 'native', target: 'C:\\Apps\\Demo.exe', box: 'Karnize' });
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
    await page.locator('summary').click();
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
