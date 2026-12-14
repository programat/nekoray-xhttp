# NekoRay 4.3.2 with XHTTP

Experimental fork based on [NekoRay 4.3.2](https://github.com/throneproj/Throne/tree/c10bdc36ff425a68438132d65228b6e558961021), before the rename to Throne.

The [sing-box 1.14.9](https://github.com/SagerNet/sing-box/releases/tag/v1.14.9) router delegates VLESS XHTTP REALITY connections to [Xray-core 26.11.9](https://github.com/XTLS/Xray-core/releases/tag/v26.11.9) inside `nekobox_core`. The GUI still uses the same gRPC interface. No additional proxy listener or Xray executable is required.

- XHTTP support covers TCP, REALITY, no VLESS flow, `encryption=none`. Use a single profile with a mixed inbound. UDP, TUN, proxy chains and separate download transports are unsupported.
- Reimport the original VLESS link in an isolated configuration. Older imports may have lost the XHTTP path, host, mode, extra options and spider path. Mode, extra and spider path are configured through the link.
- A packaged macOS ARM64 build passed live HTTPS tests with a VLESS XHTTP REALITY profile. Hysteria2, Shadowsocks, VLESS TCP REALITY and VLESS gRPC TLS passed local configuration and startup tests using synthetic credentials. Advanced DNS rules, other platforms and TUN have not been validated.
- Build NekoRay XHTTP with `-DNKR_XHTTP_LAB=ON` on macOS. It uses `~/Library/Preferences/nekoray-xhttp`, a separate bundle ID, and a default mixed port of `127.0.0.1:12080`. Use System Proxy for XHTTP. Turn off System Proxy in any other client before enabling it here. Tun Mode is available for supported profiles. The upstream System DNS checkbox is Windows-only. Provide geoip.db and geosite.db in that preferences directory before first launch.
- This branch targets macOS. Its DNS generator targets the new typed DNS transports. Do not reuse a production config or enable legacy FakeDNS or custom DNS hijack settings. The original implementation remains on `xhttp-4.3.2`.

Build and test the core with Go 1.27 or later from the repository root.

```sh
cd core/server
export CGO_ENABLED=0
tags=with_clash_api,with_gvisor,with_quic,with_wireguard,with_utls,with_dhcp
go test -tags "$tags" ./internal/boxmain ./internal/boxbox
go build -trimpath -tags "$tags" -ldflags "-w -s -X github.com/sagernet/sing-box/constant.Version=v1.14.9" -o nekobox_core .
```

## Upstream README

Qt based Desktop cross-platform GUI proxy configuration manager (backend: sing-box)

Supports Windows / Linux / MacOS out of the box now.

### Notes on the new versions on Windows
The newest versions of Nekoray are built using the latest compilers and Qt releases, and so they need the latest `vc_redist` installed. If the app does not start and crashes, please make sure to update it.
Also few anti-virus apps may identify the `nekobox_core.exe` as trojan, this is caused by the newely added code which can be used to alter the system DNS settings to hijack all dns requests to Nekoray to route them. Some apps may also 
report `updater.exe` as trojan, this is also a false alarm caused by updater having to delete the old Nekoray files and replacing it with the new ones, which is like what many viruses do to replace your files with encrypted ones for ransoming purposes.

### How to run on Windows7
Maintaining a windows7 build is no longer feasable, use [nekoray-win7](https://github.com/parhelia512/nekoray-win7) for windows7.

### Compatiblity issues on Linux Distros
Since every Distro of Linux has its own set of libraries, you might need to manually install some packages in order for nekoray to run.
Currently known libraries that might be missing: `libxcb-cursor`. Please make sure to install them if nekoray did not start.

### Using Tun mode in MacOS after 4.2.6
To use Tun mode on MacOS, you will need to run `nekobox_core` as admin. Due to restrictive security of MacOS, all downloded apps will be quarantined which makes their content read-only. To fix this, after extracting the contents, you need to run `xattr -d com.apple.quarantine /path/to/nekoray.app` and then open the app and proceed to upgarde to admin by using Tun mode.


### GitHub Releases (Portable ZIP)

[![GitHub All Releases](https://img.shields.io/github/downloads/Mahdi-zarei/nekoray/total?label=downloads-total&logo=github&style=flat-square)](https://github.com/Mahdi-zarei/nekoray/releases)

## Proxy

- SOCKS (4/4a/5)
- HTTP(S)
- Shadowsocks
- VMess
- VLESS
- Trojan
- TUIC ( sing-box )
- NaïveProxy ( Custom Core )
- Hysteria ( Custom Core or sing-box )
- Hysteria2 ( Custom Core or sing-box )
- Custom Outbound
- Custom Config
- Custom Core

## Subscription

We support widely used link formats(like Shadowsocks and v2rayN) as well as custom
outbound and custom configs. The subscription file can contain commented lines(starting with // or #, empty lines are ignored as well),
JSON strings(can be human-readable or compact) and import links(each link should be on a separate line).

## Credits

Core:

- [SagerNet/sing-box](https://github.com/SagerNet/sing-box)

Gui:

- [Qv2ray](https://github.com/Qv2ray/Qv2ray)
- [Qt](https://www.qt.io/)
- [protobuf](https://github.com/protocolbuffers/protobuf)
- [yaml-cpp](https://github.com/jbeder/yaml-cpp)
- [zxing-cpp](https://github.com/nu-book/zxing-cpp)
- [QHotkey](https://github.com/Skycoder42/QHotkey)
