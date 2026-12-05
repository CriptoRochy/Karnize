<p align="center"><img src="docs/img/icon.png" width="112" alt="Karnize"></p>

<h1 align="center">Karnize</h1>

<p align="center"><b>A kill switch for apps.</b> When your VPN drops or your network or IP changes, Karnize freezes the apps you chose at once, and closes them if an allowed address doesn't come back.</p>

<p align="center"><a href="README.md">Русский</a></p>


## How it works

- Every half second, and right away on OS network events, Karnize checks the network. On any change the apps are frozen (Windows: `NtSuspendProcess`, macOS/Linux: `SIGSTOP`) and continue exactly where they were once an allowed IP is confirmed.
- The public IP is asked from several services at once and trusted only when they agree. IPv6, the country, the DNS resolver and trusted networks (by the router's MAC) are checked too.
- **Route to the services themselves.** Claude, ChatGPT, Codex and Perplexity are judged by the address their own servers see, which is what matters with split routing.
- If no allowed IP comes back within 20 seconds, the apps are closed, politely first. Starting one meanwhile closes it right away.
- A supervisor process restarts Karnize if it crashes; on exit everything is un-frozen.

## Install

Windows (PowerShell, no admin rights):

```powershell
irm https://raw.githubusercontent.com/CriptoRochy/Karnize/main/scripts/install.ps1 | iex
```

macOS and Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/CriptoRochy/Karnize/main/scripts/install.sh | sh
```

The installers take the files from the [latest release](https://github.com/CriptoRochy/Karnize/releases/latest) and check their SHA256.

## Settings

`config.yaml` in `%APPDATA%\Karnize`, `~/Library/Application Support/Karnize` or `~/.config/karnize`. It is commented and reloaded on the fly. New in Karnize: `route_check` and a per-app `route:` for custom apps.

## Happ Desktop

On Windows enable **Connect Happ when Karnize starts** and **Start at login**. Configure your server and per-app list once in Happ. At subsequent logins Karnize loads its configuration and requests a connection using `happ://open`. The corresponding YAML setting is `happ_connect_on_start: true`.

Enter the local SOCKS5 or HTTP address from your Happ profile under **Settings → Happ proxy**. For example, enter `socks5://127.0.0.1:10808` with the port configured in Happ. The overview displays the results of HTTPS probes through that proxy and their observed egress addresses. Probes continue after Happ restarts. An absent response may reflect the proxy, route, or probe service.

**Happ routing** exports an import link with exact domains or patterns such as `*.example.com`. Open the link in Happ and activate the imported profile there. Happ applies the rules to traffic it handles. Monitoring the proxy is independent of Karnize's existing process protection.

[Happ Desktop 4.8.3](https://github.com/Happ-proxy/happ-desktop/releases/tag/4.8.3) · [Happ profile format](https://github.com/Happ-proxy/routing_generator)

## Build from source

Go 1.26+:

```bash
git clone https://github.com/CriptoRochy/Karnize && cd Karnize
go test ./...
CGO_ENABLED=0 GOOS=windows go build -trimpath -ldflags "-H windowsgui" -o karnize.exe ./cmd/karnize
```

## License

[GPL-3.0](LICENSE). See [NOTICE](NOTICE) for attribution.
