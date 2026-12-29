# Nezha Agent
  
Agent of Nezha Monitoring

## 老系统兼容产物（fork 定制）

本 fork 每次发版额外产出三组 Windows 二进制，用补丁版 Go 工具链交叉编译。源码与主产物完全相同，
使用相同的 gRPC/proto，直接对接最新版 [nezha](https://github.com/jiangchuanso/nezha)，服务端无需改动。

| 产物 | 工具链 | 适用系统 |
| --- | --- | --- |
| `nezha-agent_windows_386_win2003.zip` | go-legacy-winxp 1.27.4（PE 5.1） | Server 2003 / 2008 32 位；也可用于更高版本 Windows 32 位 |
| `nezha-agent_windows_amd64_win2003.zip` | go-legacy-winxp 1.27.4（PE 5.1） | Server 2003 / 2008 64 位；也可用于更高版本 Windows 64 位 |
| `nezha-agent_windows_amd64_win2012.zip` | XTLS/go-win7 1.27.4（NT 6.1–6.3） | Server 2008 R2 / 2012 / 2012 R2 64 位 |
| `nezha-agent_windows_amd64.zip` | 官方 Go 1.26 | Server 2016 / 2019 64 位 |
| `nezha-agent_linux_amd64.zip` | 官方 Go 1.26 | CentOS 8 x86-64（CGO_ENABLED=0，静态链接） |
| `nezha-agent_linux_arm64.zip` | 官方 Go 1.26 | CentOS 8 aarch64（CGO_ENABLED=0，静态链接） |

选择原则：优先使用官方 Go 产物；仅在官方产物无法启动时改用补丁版产物。
补丁版产物使用社区维护的 Go 工具链，已在 XP/Server 2003/Win7 等环境做过冒烟，但仍需在目标机器实测，
尤其是 Server 2003 64 位与启用 TLS 的连接场景。

背景：官方 Go 1.11 起要求 Windows 7+，Go 1.21 起要求 Server 2016+；而当前 agent 源码需要
Go 1.20+ 的语言特性与依赖，因此单份官方 Go 产物无法覆盖 Server 2003/2008/2012。

注意：补丁版产物编译时注入 `-X main.noSelfUpdate=true`，不会自更新为官方 Go 产物而导致系统不兼容；
升级时请手动下载对应的 `-win2003` / `-win2012` 产物。

## Contributors

<!--GAMFC_DELIMITER-->
<a href="https://github.com/naiba" title="naiba"><img src="https://avatars.githubusercontent.com/u/29243953?v=4" width="50;" alt="naiba"/></a>
<a href="https://github.com/uubulb" title="UUBulb"><img src="https://avatars.githubusercontent.com/u/35923940?v=4" width="50;" alt="UUBulb"/></a>
<a href="https://github.com/funnyzak" title="Leon"><img src="https://avatars.githubusercontent.com/u/2562087?v=4" width="50;" alt="Leon"/></a>
<a href="https://github.com/zhangnew" title="zhangnew"><img src="https://avatars.githubusercontent.com/u/9146834?v=4" width="50;" alt="zhangnew"/></a>
<a href="https://github.com/AEnjoy" title="AEnjoy"><img src="https://avatars.githubusercontent.com/u/37976919?v=4" width="50;" alt="AEnjoy"/></a>
<a href="https://github.com/AkkiaS7" title="Akkia"><img src="https://avatars.githubusercontent.com/u/68485070?v=4" width="50;" alt="Akkia"/></a>
<a href="https://github.com/wwng2333" title=":D"><img src="https://avatars.githubusercontent.com/u/17147265?v=4" width="50;" alt=":D"/></a>
<a href="https://github.com/DarcJC" title="Darc Z."><img src="https://avatars.githubusercontent.com/u/53445798?v=4" width="50;" alt="Darc Z."/></a>
<a href="https://github.com/geniucker-dev" title="Geniucker Zhu"><img src="https://avatars.githubusercontent.com/u/165345526?v=4" width="50;" alt="Geniucker Zhu"/></a>
<a href="https://github.com/yuanweize" title="IYUANWEIZE"><img src="https://avatars.githubusercontent.com/u/30067203?v=4" width="50;" alt="IYUANWEIZE"/></a>
<a href="https://github.com/NewbieOrange" title="NewbieOrange"><img src="https://avatars.githubusercontent.com/u/7200314?v=4" width="50;" alt="NewbieOrange"/></a>
<a href="https://github.com/ryrenz" title="Ryrenz"><img src="https://avatars.githubusercontent.com/u/163799701?v=4" width="50;" alt="Ryrenz"/></a>
<a href="https://github.com/iilemon" title="Sean"><img src="https://avatars.githubusercontent.com/u/33201711?v=4" width="50;" alt="Sean"/></a>
<a href="https://github.com/pexcn" title="pexcn"><img src="https://avatars.githubusercontent.com/u/4590439?v=4" width="50;" alt="pexcn"/></a>
<a href="https://github.com/elysia-best" title="Yinan Qin"><img src="https://avatars.githubusercontent.com/u/39023210?v=4" width="50;" alt="Yinan Qin"/></a>
<a href="https://github.com/Zuoqiu-Yingyi" title="Yingyi / 颖逸"><img src="https://avatars.githubusercontent.com/u/49649786?v=4" width="50;" alt="Yingyi / 颖逸"/></a>
<a href="https://github.com/nowubh" title="mou"><img src="https://avatars.githubusercontent.com/u/22713482?v=4" width="50;" alt="mou"/></a>
<a href="https://github.com/miaojior" title="miaojior"><img src="https://avatars.githubusercontent.com/u/79573934?v=4" width="50;" alt="miaojior"/></a>
<a href="https://github.com/xream" title="xream"><img src="https://avatars.githubusercontent.com/u/1210282?v=4" width="50;" alt="xream"/></a>
<a href="https://github.com/xykt" title="xykt"><img src="https://avatars.githubusercontent.com/u/152045469?v=4" width="50;" alt="xykt"/></a>
<a href="https://github.com/zhdsmy" title="zhdsmy"><img src="https://avatars.githubusercontent.com/u/8348149?v=4" width="50;" alt="zhdsmy"/></a>
<a href="https://github.com/matchch" title="卖女孩的小火柴"><img src="https://avatars.githubusercontent.com/u/44471469?v=4" width="50;" alt="卖女孩的小火柴"/></a>
<a href="https://github.com/liuran001" title="baka"><img src="https://avatars.githubusercontent.com/u/32791471?v=4" width="50;" alt="baka"/></a>
<a href="https://github.com/akiasprin" title="kevi"><img src="https://avatars.githubusercontent.com/u/25278728?v=4" width="50;" alt="kevi"/></a>

<!--GAMFC_DELIMITER_END-->
