<p align="center"><img src="docs/img/icon.png" width="112" alt="Karnize"></p>

<h1 align="center">Karnize</h1>

<p align="center"><b>Kill switch для программ.</b> Упал VPN, сменилась сеть или IP - Karnize мгновенно ставит выбранные программы на паузу, а если разрешённый адрес не вернулся, закрывает их.</p>

<p align="center"><a href="README.en.md">English</a></p>

> Karnize - свободный форк [Kordon 1.2.2](https://github.com/ef1m03/kordon/tree/v1.2.2) (© Efimov Dev) под лицензией GPL-3.0. Это не Kordon и не его официальная сборка. Что изменено - в [CHANGELOG](CHANGELOG.md).

## Как это работает

```
Старт ──первая проверка──▶ Можно ◀──────── разрешённый IP ────────┐
                             │                                    │
       сменилась сеть / чужой IP / нет сети / утечка IPv6 или DNS │
                             ▼                                    │
                   Пауза (программы заморожены) ── 20 с ──▶ Закрыто
```

- Каждые полсекунды и сразу по событию системы Karnize сверяет сеть. При любом изменении программы замораживаются (Windows: `NtSuspendProcess`, macOS/Linux: `SIGSTOP`) и продолжают ровно с того же места, как только подтвердится разрешённый IP.
- Внешний IP узнаётся у нескольких сервисов сразу, верить можно, только если они согласны. Отдельно проверяются IPv6, страна, DNS-резолвер и доверенные сети (по MAC роутера).
- **Маршрут до самих сервисов.** Claude, ChatGPT, Codex и Perplexity проверяются по адресу, который видят их собственные серверы. Это важно при раздельной маршрутизации, когда часть трафика идёт мимо VPN.
- Если разрешённый IP не вернулся за 20 секунд, программы закрываются: сначала вежливо, потом принудительно. Новый запуск в это время сразу закрывается.
- Отдельный процесс-сторож перезапускает Karnize при падении. При выходе всё размораживается.

Под защиту можно взять: claude, chatgpt, codex, cursor, windsurf, copilot, gemini, perplexity, telegram, discord, slack, zoom и любые свои программы.

## Установка

Windows (PowerShell, без прав администратора):

```powershell
irm https://raw.githubusercontent.com/CriptoRochy/Karnize/main/scripts/install.ps1 | iex
```

macOS и Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/CriptoRochy/Karnize/main/scripts/install.sh | sh
```

Установщики берут файлы из [последнего релиза](https://github.com/CriptoRochy/Karnize/releases/latest) и сверяют SHA256. Сборки не подписаны платными сертификатами, поэтому SmartScreen или Gatekeeper могут предупредить.

## Настройки

`%APPDATA%\Karnize\config.yaml` (Windows), `~/Library/Application Support/Karnize/config.yaml` (macOS), `~/.config/karnize/config.yaml` (Linux). Файл с комментариями, изменения подхватываются на лету.

```yaml
apps: [claude, cursor]
custom_apps:
  - name: My App
    match: ["myapp.exe"]
    route: ["https://my-service.example/cdn-cgi/trace"]  # необязательно
allow:
  ips: ["64.137.54.0/24"]
  countries: [NL, DE]
app_rules:
  cursor:
    countries: [NL, DE, US]
grace: 20s
route_check: true
dns_check: warn   # warn | block | off
```

Команды:

```
karnize                 запустить (значок у часов / в строке меню)
karnize status          IP, страна, маршруты до сервисов и состояние
karnize allow [IP|CC]   разрешить текущий IP, адрес или подсеть, страну
karnize config          путь к config.yaml
karnize autostart on|off
karnize panel           открыть панель
karnize headless        без значка (серверы)
karnize update          обновиться до последнего релиза
```

## Сборка из исходников

Нужен Go 1.26+.

```bash
git clone https://github.com/CriptoRochy/Karnize && cd Karnize
go test ./...
CGO_ENABLED=0 GOOS=windows go build -trimpath -ldflags "-H windowsgui" -o karnize.exe ./cmd/karnize
./scripts/build-mac.sh        # macOS, на Mac
```

## Лицензия

[GPL-3.0](LICENSE). Основано на Kordon 1.2.2 © 2026 Efimov Dev, см. [NOTICE](NOTICE).

## Системная маршрутизация Windows (экспериментальная)

Служба **KarnizeRouter** работает отдельно от панели, до входа пользователя.
Домены `.ru`, `.рф`, `.su`, `.ru.net` и их поддомены выходят через указанный
физический адаптер. Для остальных адресов служба использует выбранный VPN.
При потере VPN российский маршрут продолжает работать. При остановке самой
службы установленные фильтры Windows Filtering Platform блокируют соединения
до её запуска или явного отключения режима. Настраивайте с локальной консоли.

Для установки нужны сборка Karnize из этой ветки, официальный sing-box для
Windows с TUN (конфигурация проверена с 1.12.12), IP сервера VPN и PowerShell
от администратора. Закройте ранее созданный профиль маршрутизации Happ, отключите
системный прокси, WinHTTP-прокси и другие TUN-перехватчики. Используйте системный
DNS в браузерах: при собственном DoH приложения известен только IP, который
обрабатывается по правилу VPN. Для разрешения имён служба использует DoH
Cloudflare, с раздельным маршрутом для каждой группы. При смене режима
перезапустите приложения с собственным кешем DNS.

В примерах замените тестовый IP, имена адаптеров и пути своими значениями.
Имена физических адаптеров показывает `Get-NetAdapter -Physical`.

```powershell
# Встроенный VPN Windows: в профиле должен быть задан числовой IP сервера.
.\scripts\device-router.ps1 -Physical 'Wi-Fi' -VpnName 'Рабочий VPN' -EndpointIP 203.0.113.7 -Karnize .\karnize.exe -SingBox .\sing-box.exe

# Либо v2ray/Xray: включите локальный SOCKS5, укажите IP сервера в клиенте.
.\scripts\device-router.ps1 -Physical 'Ethernet' -Socks '127.0.0.1:10808' -ProxyExecutable 'C:\v2ray\xray.exe' -EndpointIP 203.0.113.7 -Karnize .\karnize.exe -SingBox .\sing-box.exe
```

Служба использует один закреплённый адрес VPN-сервера. Для встроенного VPN
поддерживаются адаптеры PPP и Tunnel; локальный порт 35971 должен быть свободен.
В режиме SOCKS5 поддержка UDP зависит от клиента. Пока служба работает, панель показывает системный режим и Karnize освобождает
выбранные приложения из режима заморозки.

Проверка с локальной консоли: при работающем VPN откройте российский и
зарубежный сервис определения IP, отключите VPN и повторите запросы, в том
числе по IPv6 и с IP вместо имени. Российский сайт должен открыться через
провайдера; зарубежный и прямой IP должны стать недоступны. После повторного
подключения проверьте восстановление и приложение, запущенное как служба.
Журнал — `%ProgramFiles%\Karnize Device Router\router.log`.

Для возврата обычной сети выполните локально от администратора:

```powershell
.\scripts\device-router.ps1 -Remove
```

Команда останавливает службу и удаляет её фильтры. Файлы и журнал остаются
в каталоге установки. Для аварийного удаления фильтров после остановки службы
доступна команда `karnize.exe router unlock`.
