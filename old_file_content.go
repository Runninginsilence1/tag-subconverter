package main

const oldFileContent = `mode: rule
mixed-port: 7897
allow-lan: true
log-level: info
ipv6: true
external-controller: ''
secret: set-your-secret
unified-delay: true
cfw-bypass:
- localhost
- 127.*
- 10.*
- 172.16.*
- 172.17.*
- 172.18.*
- 172.19.*
- 172.20.*
- 172.21.*
- 172.22.*
- 172.23.*
- 172.24.*
- 172.25.*
- 172.26.*
- 172.27.*
- 172.28.*
- 172.29.*
- 172.30.*
- 172.31.*
- 192.168.*
- <local>
dns:
  enable: true
  listen: 127.0.0.1:9053
  default-nameserver:
  - 223.5.5.5
  - 223.6.6.6
  - 119.29.29.29
  enhanced-mode: fake-ip
  nameserver:
  - https://223.5.5.5/dns-query
  - https://223.6.6.6/dns-query
  - https://doh.pub/dns-query
  use-system-hosts: false
  ipv6: true
  fake-ip-range: 198.18.0.1/16
hosts:
  mtalk.google.com: 108.177.125.188
  tagss.pro: 104.26.4.238
external-controller-cors:
  allow-private-network: true
  allow-origins:
  - tauri://localhost
  - http://tauri.localhost
  - https://yacd.metacubex.one
  - https://metacubex.github.io
  - https://board.zash.run.place
profile:
  store-selected: true
clash-for-android:
  append-system-dns: false
tun:
  stack: gvisor
  device: Mihomo
  auto-route: true
  strict-route: false
  auto-detect-interface: true
  dns-hijack:
  - any:53
  mtu: 1500
  enable: true
external-controller-pipe: \\.\pipe\verge-mihomo`
