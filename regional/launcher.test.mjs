import assert from 'node:assert/strict';
import { once } from 'node:events';
import { mkdtemp, rm } from 'node:fs/promises';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { openRegion } from './launcher.mjs';

async function listen(handler) {
  const server = createServer(handler);
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  return { server, url: `http://127.0.0.1:${server.address().port}` };
}

test('regional browser settings, storage separation and proxy without fallback', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'karnize-region-'));
  t.after(() => rm(dir, { recursive: true, force: true }));
  let directHits = 0;
  let language;
  const site = await listen((_, res) => {
    directHits++;
    res.end('direct');
  });
  t.after(() => site.server.close());
  const proxy = await listen((req, res) => {
    language = req.headers['accept-language'];
    res.writeHead(200, { 'Content-Type': 'text/html' });
    res.end('<title>proxied</title>');
  });
  t.after(() => proxy.server.close());
  const browser = {
    headless: true,
    ...(process.env.KARNIZE_TEST_CHANNEL ? { channel: process.env.KARNIZE_TEST_CHANNEL } : {}),
    ...(process.env.KARNIZE_TEST_CHROMIUM ? {
      executablePath: process.env.KARNIZE_TEST_CHROMIUM, chromiumSandbox: false,
    } : {}),
  };
  const profile = { locale: 'de-DE', timezone: 'Europe/Berlin', location: { latitude: 52.52, longitude: 13.405 } };
  const input = { target: site.url, proxy: proxy.url, profile, directory: join(dir, 'first') };
  const first = await openRegion(input, browser);
  try {
    assert.deepEqual(first.observed, { locale: 'de-DE', timezone: 'Europe/Berlin' });
    assert.match(language, /^de-DE/i);
    const page = first.context.pages()[0];
    assert.equal(await page.title(), 'proxied');
    const location = await page.evaluate(() => new Promise((resolve, reject) =>
      navigator.geolocation.getCurrentPosition(
        ({ coords }) => resolve({ latitude: coords.latitude, longitude: coords.longitude }), reject,
        { timeout: 5000 })));
    assert.deepEqual(location, profile.location);
    await page.evaluate(() => localStorage.setItem('test', 'persisted'));
  } finally {
    await first.context.close();
  }
  for (const [directory, expected] of [[input.directory, 'persisted'], [join(dir, 'other'), null]]) {
    const { context } = await openRegion({ ...input, directory }, browser);
    try {
      assert.equal(await context.pages()[0].evaluate(() => localStorage.getItem('test')), expected);
    } finally {
      await context.close();
    }
  }
  await new Promise(resolve => proxy.server.close(resolve));
  await assert.rejects(openRegion(input, browser), /ERR_PROXY_CONNECTION_FAILED/);
  assert.equal(directHits, 0);
});

test('validates numeric loopback proxy endpoints', async () => {
  const { parseHappEndpoint } = await import('./launcher.mjs');
  assert.equal(parseHappEndpoint('http://127.0.0.2:8080'), 'http://127.0.0.2:8080');
  assert.equal(parseHappEndpoint('socks5://[0:0:0:0:0:0:0:1]:10808'), 'socks5://[::1]:10808');
  assert.equal(parseHappEndpoint('http://[::ffff:127.0.0.2]:8080'), 'http://127.0.0.2:8080');
  for (const proxy of ['http://192.0.2.1:8080', 'http://localhost:8080', 'http://127.0.0.1:0',
    'http://127.0.0.1:65536', 'http://127.0.0.1:8080/', 'http://127.0.0.1:8080?']) {
    assert.throws(() => parseHappEndpoint(proxy), /loopback/);
  }
});

test('reports the final HTTP response without hiding the error page', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'karnize-response-'));
  t.after(() => rm(dir, {recursive:true, force:true}));
  const proxy = await listen((req, res) => {
    if (req.url.endsWith('/redirect')) {
      res.writeHead(302, {Location:'http://example.test/failure'});
    } else if (req.url.endsWith('/empty')) {
      res.writeHead(204);
    } else {
      res.writeHead(502, {'Content-Type':'text/html'});
    }
    res.end('<title>QA response</title>');
  });
  t.after(() => proxy.server.close());
  const r = await openRegion({ directory:dir, target:'http://example.test/redirect', proxy:proxy.url,
    profile:{locale:'de-DE', timezone:'Europe/Berlin'} },
  {headless:true, channel:process.env.KARNIZE_TEST_CHANNEL,
    executablePath:process.env.KARNIZE_TEST_CHROMIUM, chromiumSandbox:!process.env.KARNIZE_TEST_CHROMIUM});
  try {
    assert.equal(r.httpStatus,502);
    assert.equal(await r.context.pages()[0].title(),'QA response');
    assert.equal(r.observed.locale,'de-DE');
  } finally { await r.context.close(); }
  const empty = await openRegion({ directory:dir, target:'http://example.test/empty', proxy:proxy.url,
    profile:{locale:'de-DE', timezone:'Europe/Berlin'} },
  {headless:true, channel:process.env.KARNIZE_TEST_CHANNEL,
    executablePath:process.env.KARNIZE_TEST_CHROMIUM, chromiumSandbox:!process.env.KARNIZE_TEST_CHROMIUM});
  try { assert.equal(empty.httpStatus,204); } finally { await empty.context.close(); }

});
