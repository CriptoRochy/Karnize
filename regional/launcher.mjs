import { chromium } from 'playwright';
import { pathToFileURL } from 'node:url';

export function parseHappEndpoint(proxy) {
  const match = /^(http|socks5):\/\/(127(?:\.(?:0|[1-9][0-9]{0,2})){3}|\[[a-f\d:.]+\]):(\d+)$/i.exec(proxy.trim());
  const invalid = 'Configure a loopback Happ HTTP or SOCKS5 proxy';
  if (!match || Number(match[3]) < 1 || Number(match[3]) > 65535) throw new Error(invalid);
  let host;
  try {
    host = new URL(`http://${match[2]}`).hostname;
  } catch {
    throw new Error(invalid);
  }
  const mapped = /^\[::ffff:(7f[0-9a-f]{2}):([0-9a-f]{1,4})\]$/.exec(host);
  if (mapped) {
    const upper = Number.parseInt(mapped[1], 16);
    const lower = Number.parseInt(mapped[2], 16);
    host = `127.${upper & 255}.${lower >> 8}.${lower & 255}`;
  }
  if (!host.startsWith('127.') && host !== '[::1]') throw new Error(invalid);
  return `${match[1].toLowerCase()}://${host}:${Number(match[3])}`;
}

export async function openRegion({ directory, target, proxy, profile }, browser = { channel: 'msedge' }) {
  const url = new URL(target);
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.port === '0') {
    throw new Error('Invalid web address');
  }
  const endpoint = parseHappEndpoint(proxy);
  const context = await chromium.launchPersistentContext(directory, {
    ...browser,
    headless: browser.headless ?? false,
    chromiumSandbox: browser.chromiumSandbox ?? true,
    locale: profile.locale,
    timezoneId: profile.timezone,
    geolocation: profile.location ?? undefined,
    proxy: { server: endpoint, bypass: '<-loopback>' },
    args: ['--force-webrtc-ip-handling-policy=disable_non_proxied_udp', '--disable-quic'],
    timeout: 15000,
  });
  try {
    if (profile.location) await context.grantPermissions(['geolocation'], { origin: url.origin });
    const page = context.pages()[0] ?? await context.newPage();
    let navigationStatus = 0;
    const captureResponse = response => {
      if (response.request().isNavigationRequest() && response.frame() === page.mainFrame()) {
        navigationStatus = response.status();
      }
    };
    page.on('response', captureResponse);
    let response;
    try {
      response = await page.goto(url.href, { waitUntil: 'commit', timeout: 15000 });
    } catch (error) {
      // Chromium aborts a navigation that deliberately has no response body.
      if ((navigationStatus !== 204 && navigationStatus !== 205) || !error.message.includes('ERR_ABORTED')) throw error;
    } finally {
      page.off('response', captureResponse);
    }
    const httpStatus = response?.status() ?? navigationStatus;
    const observed = await page.evaluate(() => ({
      locale: navigator.language,
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    }));
    return { context, observed, httpStatus };
  } catch (error) {
    await context.close();
    throw error;
  }
}

async function main() {
  let input = '';
  for await (const chunk of process.stdin) input += chunk;
  try {
    const { context, observed, httpStatus } = await openRegion(JSON.parse(input));
    // Capture the close event before notifying the caller.
    const closed = new Promise(resolve => context.once('close', resolve));
    process.stdout.write(JSON.stringify({ observed, httpStatus }) + '\n');
    await closed;
  } catch (error) {
    const message = error.message;
    const code = message.match(/net::(ERR_[A-Z_]+)/)?.[1];
    const reason = code ? `Navigation failed via the configured proxy (${code})`
      : 'Failed to start the regional Edge profile. Check Edge, the proxy and profile settings.';
    process.stdout.write(JSON.stringify({ error: reason }) + '\n');
    process.exitCode = 1;
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) await main();
