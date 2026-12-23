# Reloc IPA

Apple 网络定位改写工具（基于 Reukix/Reloc2，AGPL-3.0）的 iOS 版。

## 下载
到 Releases 下载 `Reloc-unsigned.ipa`，用自己的开发者证书签名后安装（未签名包不能直接装）。

## 使用
1. 打开 App 点「启动服务端」，保持前台。
2. Loon 把 5 个定位域名分流到本机 IP:8463：
   gs-loc.apple.com / gs-loc-cn.apple.com / gsp-ssl.ls.apple.com / bluedot.is.autonavi.com / bluedot.is.autonavi.com.gds.alibabadns.com
3. Safari 打开本机 IP:8464 选点保存。
4. 刷新定位：关定位服务 → 飞行模式（Wi-Fi/蓝牙都关）等 10 秒 → 关飞行模式 → 开定位服务。

仅影响 Wi-Fi/基站网络定位，不是 GPS。iOS 27.3.1 / 18.7.13 / 17.7.12 及之后漏洞已修复，不能用。
